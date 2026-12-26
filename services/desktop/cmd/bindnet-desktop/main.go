// Command bindnet-desktop é o Bindnet no computador: ícone na bandeja, pedidos, ficheiros e controlo do serviço.
package main

import (
	"context"
	"flag"
	"fmt"
	"io"
	"log"
	"os"
	"os/signal"
	"path/filepath"
	"syscall"

	"bindnet/desktop/internal/config"
	"bindnet/desktop/internal/instance"
	"bindnet/desktop/internal/tray"
)

// version é definida na compilação.
var version = "dev"

var running *app

// kxfControl responde ao KXF Launcher: abrir de novo o atalho mostra a janela já aberta.
func kxfControl(command string) (any, bool) {
	if running == nil {
		return nil, false
	}
	switch command {
	case "focus":
		running.ShowWindow("")
	case "stop":
		running.Quit()
	default:
		return nil, false
	}
	return "ok", true
}

func main() {
	background := flag.Bool("background", false, "só o ícone, sem abrir a janela")
	quit := flag.Bool("quit", false, "fecha o Bindnet que estiver aberto")
	showVersion := flag.Bool("version", false, "mostra a versão")
	flag.Parse()
	if *showVersion {
		fmt.Println(version)
		return
	}
	log.SetPrefix("[bindnet-desktop] ")
	log.SetFlags(log.LstdFlags | log.Lmsgprefix)
	if err := run(*background, *quit); err != nil {
		log.Fatal(err)
	}
}

func run(background, quit bool) error {
	dir, err := config.Dir()
	if err != nil {
		return err
	}
	owned, err := instance.Acquire(dir)
	if err != nil {
		return err
	}
	if owned == nil {
		if quit {
			return instance.Ask(dir, "quit")
		}
		if background {
			return nil
		}
		return instance.Ask(dir, "show")
	}
	defer owned.Close()
	if quit {
		return nil
	}
	if file, err := os.OpenFile(filepath.Join(dir, "bindnet-desktop.log"), os.O_CREATE|os.O_WRONLY|os.O_TRUNC, 0o600); err == nil {
		defer file.Close()
		// O ficheiro primeiro: num programa gráfico do Windows a consola não existe e falha.
		log.SetOutput(io.MultiWriter(file, os.Stderr))
	}
	project := os.Getenv("BINDNET_COMPOSE_PROJECT")
	if project == "" {
		project = "bindnet"
	}
	a, err := newApp(dir, project)
	if err != nil {
		return err
	}
	running = a
	if err := owned.Publish(a.server.Descriptor()); err != nil {
		return err
	}
	go func() { logged("servir a janela", a.server.Serve()) }()
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	go func() { <-ctx.Done(); a.Quit() }()
	log.Printf("versão %s iniciada", version)
	a.tray.Run(func() {
		go a.watch(ctx)
		if !background || !tray.Available {
			a.ShowWindow("")
		}
	})
	return nil
}
