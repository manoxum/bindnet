package mobile

import (
	"context"
	"fmt"
	"os"
	"os/exec"
	"strconv"
	"strings"
	"syscall"
	"unsafe"
)

const (
	deviceName = "mob0"
	deviceMTU  = 1400 // o mesmo do app: folga para o OpenVPN por baixo
	network    = "10.98.0.0/24"
)

// openDevice cria a interface por onde os pacotes dos celulares entram no
// encaminhamento deste contentor. So existe dentro do namespace dele.
func openDevice(ctx context.Context) (*os.File, error) {
	fd, err := syscall.Open("/dev/net/tun", syscall.O_RDWR|syscall.O_CLOEXEC, 0)
	if err != nil {
		return nil, fmt.Errorf("/dev/net/tun: %w", err)
	}
	var request struct {
		name  [16]byte
		flags uint16
		_     [22]byte
	}
	copy(request.name[:], deviceName)
	request.flags = syscall.IFF_TUN | syscall.IFF_NO_PI
	if _, _, errno := syscall.Syscall(syscall.SYS_IOCTL, uintptr(fd), syscall.TUNSETIFF, uintptr(unsafe.Pointer(&request))); errno != 0 {
		_ = syscall.Close(fd)
		return nil, fmt.Errorf("criar %s: %w", deviceName, errno)
	}
	if err := syscall.SetNonblock(fd, true); err != nil {
		_ = syscall.Close(fd)
		return nil, err
	}
	file := os.NewFile(uintptr(fd), deviceName)
	for _, args := range [][]string{
		{"link", "set", deviceName, "mtu", strconv.Itoa(deviceMTU), "up"},
		{"-4", "route", "replace", network, "dev", deviceName},
	} {
		if out, err := exec.CommandContext(ctx, "ip", args...).CombinedOutput(); err != nil {
			_ = file.Close()
			return nil, fmt.Errorf("ip %s: %s", strings.Join(args, " "), strings.TrimSpace(string(out)))
		}
	}
	return file, nil
}
