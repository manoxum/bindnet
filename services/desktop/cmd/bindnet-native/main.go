//go:build linux

// Command bindnet-native é o Bindnet completo para Linux sem Docker: traz os serviços dentro,
// instala-os como unidades systemd e controla-os.
package main

import (
	"context"
	"embed"
	"errors"
	"fmt"
	"io"
	"log"
	"os"
	"os/signal"
	"syscall"

	"bindnet/desktop/internal/native"
)

// version é definida na compilação.
var version = "dev"

// O pacote é criado por «make native-payload» e não está no repositório.
//
//go:embed all:payload
var embedded embed.FS

const usage = `Uso: bindnet-native [comando]

  (sem comando)   instala se for preciso e abre o painel
  install         instala ou atualiza, mantendo os dados
  uninstall       retira os serviços; com --purge apaga também os dados
  start | stop | restart
  status          estado de cada serviço
  apply           aplica alterações feitas em /etc/bindnet/bindnet.env
  credentials     utilizador e senha criados na instalação
  version
`

func main() {
	log.SetPrefix("[bindnet-native] ")
	log.SetFlags(log.Lmsgprefix)
	if len(os.Args) == 2 && os.Args[1] == "names" {
		log.Fatal(native.ServeNames()) // termina com o sinal do systemd, sem o tratar
	}
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	if err := run(ctx, os.Args[1:]); err != nil {
		log.Fatal(err)
	}
}

func run(ctx context.Context, arguments []string) error {
	if len(arguments) == 0 {
		return open(ctx)
	}
	report := func(step string) { fmt.Println(step) }
	switch arguments[0] {
	case "install":
		if err := install(ctx, report); err != nil || len(arguments) < 2 || arguments[1] != "--setup" {
			return err
		}
		// Para a página de instalação, que mostra a senha uma vez.
		username, password, err := native.Credentials()
		fmt.Printf("credentials\t%s\t%s\n", username, password)
		return err
	case "uninstall":
		return native.Uninstall(ctx, len(arguments) > 1 && arguments[1] == "--purge")
	case "apply":
		return native.Apply(ctx, report)
	case "start", "stop", "restart":
		return native.Control(ctx, arguments[0])
	case "status":
		return status(ctx)
	case "credentials":
		return credentials()
	case "version", "--version":
		fmt.Println(version)
		return nil
	// Usados pelas unidades systemd.
	case "network-up":
		return native.NetworkUp()
	case "ready":
		if len(arguments) == 2 {
			return native.WaitReady(ctx, arguments[1])
		}
	case "network-down":
		return native.NetworkDown()
	}
	fmt.Print(usage)
	return fmt.Errorf("comando desconhecido: %s", arguments[0])
}

func install(ctx context.Context, report func(string)) error {
	payload, err := embedded.Open("payload/bindnet.tar.zst")
	if err != nil {
		return errors.New("este programa foi compilado sem os serviços; use o instalador do Bindnet")
	}
	defer payload.Close()
	if err := native.Install(ctx, io.Reader(payload), report); err != nil {
		return err
	}
	report("O Bindnet está pronto em " + native.PanelURL(nil))
	return nil
}

func status(ctx context.Context) error {
	if !native.Installed() {
		return errors.New("o Bindnet sem Docker não está instalado neste computador")
	}
	states, err := native.States(ctx)
	if err != nil {
		return err
	}
	for _, state := range states {
		fmt.Printf("%-14s %s\n", state.Name, state.Status)
	}
	return nil
}

func credentials() error {
	username, password, err := native.Credentials()
	if errors.Is(err, os.ErrPermission) {
		return errors.New("precisa de permissões de administrador: sudo bindnet-native credentials")
	}
	if err != nil {
		return err
	}
	fmt.Printf("%s\n%s\n", username, password)
	return nil
}
