// vpn-snx liga o Bindnet a uma rede interna por um gateway Check Point (SNX) e
// encaminha para la o que o host lhe entregar. Ver docs/SoT/vpn.md.
package main

import (
	"context"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"bindnet/vpn-snx/internal/api"
	"bindnet/vpn-snx/internal/client"
	"bindnet/vpn-snx/internal/link"
)

const (
	listen   = ":4576"
	settings = "/data/snx.json"
	resolver = "/etc/resolv.conf"
)

func main() {
	if len(os.Args) == 2 && os.Args[1] == "healthcheck" {
		response, err := (&http.Client{Timeout: 3 * time.Second}).Get("http://127.0.0.1" + listen + "/health")
		if err != nil || response.StatusCode != http.StatusOK {
			os.Exit(1)
		}
		return
	}
	ctx, cancel := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer cancel()
	token := os.Getenv("VPN_EGRESS_TOKEN")
	if len(token) < 24 {
		// Como no vpn-egress: sem token nao ha API segura; fica parado, sem reiniciar em ciclo.
		log.Print("[vpn-snx] VPN_EGRESS_TOKEN ausente ou com menos de 24 caracteres: servico inativo")
		<-ctx.Done()
		return
	}
	if err := link.InstallFirewall(); err != nil {
		log.Fatal(err)
	}
	// Ligado, o SNX troca o DNS do contentor pelo da rede interna. Se cair sem o
	// repor, o nome do gateway deixava de se resolver.
	original, err := os.ReadFile(resolver)
	if err != nil {
		log.Fatal(err)
	}
	restore := func() {
		if err := os.WriteFile(resolver, original, 0o644); err != nil {
			log.Printf("[vpn-snx] DNS nao reposto: %v", err)
		}
	}
	snx := link.New(settings, client.SNX{Program: "/usr/bin/snx", StateDir: "/etc/snx"}, restore)
	done := make(chan struct{})
	go func() {
		defer close(done)
		snx.Run(ctx)
	}()
	server := &http.Server{Addr: listen, Handler: api.New(token, snx), ReadHeaderTimeout: 5 * time.Second, IdleTimeout: 30 * time.Second}
	go func() {
		<-ctx.Done()
		_ = server.Close()
	}()
	if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
		log.Fatal(err)
	}
	<-done
}
