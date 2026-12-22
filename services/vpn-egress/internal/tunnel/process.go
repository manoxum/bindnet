package tunnel

import (
	"bindnet/vpn-egress/internal/tunnel/routing"
	"bindnet/vpn-egress/internal/vpngate"
	"context"
	"fmt"
	"io"
	"net"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"
)

type process struct {
	cmd       *exec.Cmd
	done      chan error
	device    string
	directory string
}

func start(ctx context.Context, server vpngate.Server, config routing.Config) (*process, error) {
	if err := config.Validate(); err != nil {
		return nil, err
	}
	dir := filepath.Join("/run/vpn", config.Device)
	started := false
	defer func() {
		if !started {
			_ = os.RemoveAll(dir)
		}
	}()
	if err := os.MkdirAll(dir, 0700); err != nil {
		return nil, err
	}
	if err := os.WriteFile(filepath.Join(dir, "client.ovpn"), []byte(workerProfile(server.Profile, config.Device, dir)), 0600); err != nil {
		return nil, err
	}
	username, password := "vpn", "vpn"
	if server.Username != "" {
		username, password = server.Username, server.Password
	}
	if err := os.WriteFile(filepath.Join(dir, "auth"), []byte(username+"\n"+password+"\n"), 0600); err != nil {
		return nil, err
	}
	cmd := exec.CommandContext(ctx, "openvpn", "--config", filepath.Join(dir, "client.ovpn"),
		"--dev", config.Device, "--auth-user-pass", filepath.Join(dir, "auth"), "--route-noexec", "--route-nopull", "--disable-dco")
	cmd.Stdout, cmd.Stderr = io.Discard, io.Discard
	if err := cmd.Start(); err != nil {
		return nil, err
	}
	started = true
	p := &process{cmd: cmd, done: make(chan error, 1), device: config.Device, directory: dir}
	go func() { p.done <- cmd.Wait() }()
	return p, nil
}

func (p *process) stop() {
	if p == nil {
		return
	}
	if p.directory != "" {
		defer os.RemoveAll(p.directory)
	}
	_ = p.cmd.Process.Signal(os.Interrupt)
	select {
	case <-p.done:
	case <-time.After(3 * time.Second):
		_ = p.cmd.Process.Kill()
		<-p.done
	}
}

func (p *process) wait(ctx context.Context) error {
	ticker := time.NewTicker(time.Second)
	defer ticker.Stop()
	for {
		select {
		case err := <-p.done:
			p.done <- err
			return fmt.Errorf("OpenVPN exited before probe")
		case <-ctx.Done():
			return ctx.Err()
		case <-ticker.C:
			device, err := net.InterfaceByName(p.device)
			if err != nil {
				continue
			}
			addresses, _ := device.Addrs()
			if len(addresses) > 0 {
				return nil
			}
		}
	}
}

// Profiles are rebuilt from permitted directives before reaching this point.
// Override the generated device/auth paths without modifying certificate blocks.
func workerProfile(profile, device, dir string) string {
	profile = strings.Replace(profile, "dev tun0\n", "dev "+device+"\n", 1)
	profile = strings.Replace(profile, "redirect-gateway def1\n", "route-noexec\n", 1)
	return strings.Replace(profile, "auth-user-pass /run/vpn/auth\n", "auth-user-pass "+filepath.Join(dir, "auth")+"\n", 1)
}
