// Package openvpn corre um processo OpenVPN por dispositivo tunN.
package openvpn

import (
	"bindnet/vpn-egress/internal/tunnel/routing"
	"bindnet/vpn-egress/internal/vpngate"
	"context"
	"fmt"
	"net"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"
)

type Process struct {
	cmd       *exec.Cmd
	Done      chan error
	device    string
	directory string
	tail      *logTail
}

func Start(ctx context.Context, server vpngate.Server, config routing.Config) (*Process, error) {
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
	authArgs, err := prepareAuthentication(server, dir)
	if err != nil {
		return nil, err
	}
	args := []string{"--config", filepath.Join(dir, "client.ovpn"), "--dev", config.Device, "--route-noexec", "--route-nopull", "--disable-dco"}
	args = append(args, authArgs...)
	cmd := exec.CommandContext(ctx, "openvpn", args...)

	tail := &logTail{}
	cmd.Stdout, cmd.Stderr = tail, tail
	if err := cmd.Start(); err != nil {
		return nil, err
	}
	started = true
	p := &Process{cmd: cmd, Done: make(chan error, 1), device: config.Device, directory: dir, tail: tail}
	go func() { p.Done <- cmd.Wait() }()
	return p, nil
}

func (p *Process) Stop() {
	if p == nil {
		return
	}
	if p.directory != "" {
		defer os.RemoveAll(p.directory)
	}
	_ = p.cmd.Process.Signal(os.Interrupt)
	select {
	case <-p.Done:
	case <-time.After(3 * time.Second):
		_ = p.cmd.Process.Kill()
		<-p.Done
	}
}

func (p *Process) Wait(ctx context.Context) error {
	ticker := time.NewTicker(time.Second)
	defer ticker.Stop()
	for {
		select {
		case err := <-p.Done:
			p.Done <- err
			if reason := p.tail.reason(); reason != "" {
				return fmt.Errorf("OpenVPN exited before probe: %s", reason)
			}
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
