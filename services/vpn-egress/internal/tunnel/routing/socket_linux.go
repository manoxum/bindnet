// Package routing isolates VPN workers using device-bound, marked sockets and
// separate policy-routing tables in this container's network namespace.
package routing

import (
	"fmt"
	"strconv"
	"syscall"
)

const BaseMark = 0x5745
const Slots = 8

type Config struct {
	Device string
	Mark   uint32
}

func (c Config) Validate() error {
	index := int(c.Mark) - BaseMark
	if index < 0 || index >= Slots || c.Device != "tun"+strconv.Itoa(index) {
		return fmt.Errorf("invalid VPN routing slot")
	}
	return nil
}

// Control applies equally to the resolver's UDP/TCP sockets and origin sockets.
func (c Config) Control(_, _ string, raw syscall.RawConn) error {
	if err := c.Validate(); err != nil {
		return err
	}
	var err error
	if e := raw.Control(func(fd uintptr) {
		err = syscall.SetsockoptString(int(fd), syscall.SOL_SOCKET, syscall.SO_BINDTODEVICE, c.Device)
		if err == nil {
			err = syscall.SetsockoptInt(int(fd), syscall.SOL_SOCKET, syscall.SO_MARK, int(c.Mark))
		}
	}); e != nil {
		return e
	}
	return err
}
