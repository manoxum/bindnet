// Package client conversa com o cliente SNX da Check Point. O programa so aceita
// a senha e a confirmacao do certificado num terminal, por isso corre num pty.
package client

import (
	"os"
	"os/exec"
	"strconv"
	"syscall"
	"unsafe"
)

// ioctl sem File.Fd(): esse poria o ficheiro em modo bloqueante e fechar o terminal
// deixava de acordar quem esta a ler.
func ioctl(file *os.File, request uintptr, value *int32) error {
	raw, err := file.SyscallConn()
	if err != nil {
		return err
	}
	var errno syscall.Errno
	if err := raw.Control(func(fd uintptr) {
		_, _, errno = syscall.Syscall(syscall.SYS_IOCTL, fd, request, uintptr(unsafe.Pointer(value)))
	}); err != nil {
		return err
	}
	if errno != 0 {
		return errno
	}
	return nil
}

// startOnPTY arranca cmd com um terminal so dele e devolve o outro lado.
func startOnPTY(cmd *exec.Cmd) (*os.File, error) {
	master, err := os.OpenFile("/dev/ptmx", os.O_RDWR|syscall.O_NOCTTY, 0)
	if err != nil {
		return nil, err
	}
	var unlock, number int32
	if err = ioctl(master, syscall.TIOCSPTLCK, &unlock); err == nil {
		err = ioctl(master, syscall.TIOCGPTN, &number)
	}
	if err != nil {
		master.Close()
		return nil, err
	}
	terminal, err := os.OpenFile("/dev/pts/"+strconv.Itoa(int(number)), os.O_RDWR|syscall.O_NOCTTY, 0)
	if err != nil {
		master.Close()
		return nil, err
	}
	defer terminal.Close()
	cmd.Stdin, cmd.Stdout, cmd.Stderr = terminal, terminal, terminal
	cmd.SysProcAttr = &syscall.SysProcAttr{Setsid: true, Setctty: true}
	if err := cmd.Start(); err != nil {
		master.Close()
		return nil, err
	}
	return master, nil
}
