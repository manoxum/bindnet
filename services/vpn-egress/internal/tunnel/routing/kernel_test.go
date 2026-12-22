package routing

import (
	"fmt"
	"net"
	"os"
	"os/exec"
	"strings"
	"syscall"
	"testing"
	"unsafe"
)

// Run only in a disposable NET_ADMIN container, never in the host namespace.
func TestKernelKeepsConcurrentMarkedRoutesAndSocketsIndependent(t *testing.T) {
	if os.Getenv("WEBYOMI_VPN_ROUTING_TEST") != "1" {
		t.Skip("requires a disposable NET_ADMIN network namespace")
	}
	ip := func(args ...string) string {
		t.Helper()
		out, err := exec.Command("ip", args...).CombinedOutput()
		if err != nil {
			t.Fatalf("ip %v: %s: %v", args, out, err)
		}
		return string(out)
	}
	if err := InstallFirewall(); err != nil {
		t.Fatal(err)
	}
	for index := range 2 {
		config := Config{fmt.Sprintf("tun%d", index), uint32(BaseMark + index)}
		ip("link", "add", config.Device, "type", "dummy")
		t.Cleanup(func() { _ = exec.Command("ip", "link", "del", config.Device).Run() })
		ip("address", "add", fmt.Sprintf("10.31.%d.1/24", index), "dev", config.Device)
		ip("link", "set", config.Device, "up")
		if err := config.Install(t.Context()); err != nil {
			t.Fatal(err)
		}
		t.Cleanup(config.Remove)
		if route := ip("-4", "route", "get", "8.8.8.8", "mark", fmt.Sprint(config.Mark)); !strings.Contains(route, "dev "+config.Device) {
			t.Fatalf("slot resolved outside its tunnel: %s", route)
		}
		for _, network := range []string{"udp4", "tcp4"} {
			assertSocketSlot(t, network, config)
		}
	}
	ip("link", "del", "tun0")
	if out, err := exec.Command("ip", "-4", "route", "get", "8.8.8.8", "mark", fmt.Sprint(BaseMark)).CombinedOutput(); err == nil {
		t.Fatalf("dead worker escaped into main: %s", out)
	}
	if route := ip("-4", "route", "get", "8.8.8.8", "mark", fmt.Sprint(BaseMark+1)); !strings.Contains(route, "dev tun1") {
		t.Fatal("one worker stopping interrupted another", route)
	}
}

func assertSocketSlot(t *testing.T, network string, config Config) {
	t.Helper()
	// Both resolver transports and origin TCP use the exact same Control hook.
	typeValue := syscall.SOCK_DGRAM
	if network == "tcp4" {
		typeValue = syscall.SOCK_STREAM
	}
	fd, err := syscall.Socket(syscall.AF_INET, typeValue, 0)
	if err != nil {
		t.Fatal(err)
	}
	file := os.NewFile(uintptr(fd), "vpn-slot")
	defer file.Close()
	raw, err := file.SyscallConn()
	if err != nil {
		t.Fatal(err)
	}
	if err := config.Control(network, net.JoinHostPort("8.8.8.8", "443"), raw); err != nil {
		t.Fatal(err)
	}
	var name [16]byte
	length := uint32(len(name))
	_, _, errno := syscall.Syscall6(syscall.SYS_GETSOCKOPT, uintptr(fd), syscall.SOL_SOCKET,
		syscall.SO_BINDTODEVICE, uintptr(unsafe.Pointer(&name[0])), uintptr(unsafe.Pointer(&length)), 0)
	if errno != 0 {
		t.Fatal(errno)
	}
	device := strings.TrimRight(string(name[:]), "\x00")
	mark, _ := syscall.GetsockoptInt(fd, syscall.SOL_SOCKET, syscall.SO_MARK)
	if device != config.Device || uint32(mark) != config.Mark {
		t.Fatal("socket crossed worker", network, device, mark)
	}
}
