package main

import (
	"bindnet/vpn-egress/internal/broker"
	"bindnet/vpn-egress/internal/forward"
	"bindnet/vpn-egress/internal/gateway"
	"bindnet/vpn-egress/internal/mobile"
	"bindnet/vpn-egress/internal/selection"
	"bindnet/vpn-egress/internal/tunnel"
	"context"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"
	"strconv"
	"syscall"
	"time"
)

func main() {
	if len(os.Args) == 2 && os.Args[1] == "healthcheck" {
		client := &http.Client{Timeout: 3 * time.Second}
		res, err := client.Get("http://127.0.0.1:4575/health")
		if err != nil {
			os.Exit(1)
		}
		res.Body.Close()
		if res.StatusCode != 200 {
			os.Exit(1)
		}
		return
	}
	token := os.Getenv("VPN_EGRESS_TOKEN")
	if len(token) < 24 {
		// Sem token nao ha API segura: fica parado (sem crash em loop) ate o operador o definir.
		log.Print("[vpn-egress] VPN_EGRESS_TOKEN ausente ou com menos de 24 caracteres: servico inativo (defina-o no .env)")
		stop, cancelWait := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
		defer cancelWait()
		<-stop.Done()
		return
	}
	maxWorkers := 8
	if raw := os.Getenv("VPN_MAX_TUNNELS"); raw != "" {
		count, err := strconv.Atoi(raw)
		if err != nil || count < 1 || count > gateway.MaxWorkers {
			log.Fatal("VPN_MAX_TUNNELS must be between 1 and 8")
		}
		maxWorkers = count
	}
	if err := tunnel.InstallFirewall(); err != nil {
		log.Fatal(err)
	}
	ctx, cancel := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer cancel()
	root := os.Getenv("VPN_DATA_DIR")
	if root == "" {
		root = "/data"
	}
	if err := forward.InstallFirewall(ctx); err != nil {
		log.Fatal(err)
	}
	manager := gateway.New(ctx, root, maxWorkers)
	source := forward.SourceFunc(func(c context.Context, policy selection.Policy) (forward.Lease, error) {
		hold, err := manager.Hold(c, policy)
		if err != nil {
			return nil, err
		}
		return hold, nil
	})
	clients := forward.New(source)
	clients.Reset(ctx)
	// Estado separado do hotspot: cada chamador manda a sua lista completa.
	phones := mobile.NewRouter(forward.New(source))
	go phones.Run(ctx)
	service := broker.New(manager, token)
	service.Handle("/vpn/clients", forward.NewHandler(clients))
	service.Handle("/vpn/mobile", phones.Handler())
	server := &http.Server{Addr: os.Getenv("VPN_LISTEN_ADDR"), Handler: service,
		ReadHeaderTimeout: 5 * time.Second, IdleTimeout: 30 * time.Second, MaxHeaderBytes: 32 << 10}
	if server.Addr == "" {
		server.Addr = ":4575"
	}
	go func() {
		<-ctx.Done()
		shutdown, stop := context.WithTimeout(context.Background(), 5*time.Second)
		defer stop()
		clients.Reset(shutdown)
		_ = server.Shutdown(shutdown)
	}()
	if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
		log.Fatal(fmt.Errorf("broker: %w", err))
	}
}
