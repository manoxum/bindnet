package native

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"strings"

	"github.com/vishvananda/netlink"
	"golang.org/x/sys/unix"
)

// NetworkUp cria a ponte, um espaço de rede por serviço e as regras. Pode repetir-se.
func NetworkUp() error {
	plan, err := loadNetwork()
	if err != nil {
		return err
	}
	if err := NetworkDown(); err != nil {
		return err
	}
	bridge := &netlink.Bridge{LinkAttrs: netlink.LinkAttrs{Name: bridgeName}}
	if err := netlink.LinkAdd(bridge); err != nil {
		return fmt.Errorf("criar %s: %w", bridgeName, err)
	}
	address, _ := netlink.ParseAddr(bridgeIP + "/24")
	if err := errors.Join(netlink.AddrAdd(bridge, address), netlink.LinkSetUp(bridge)); err != nil {
		return err
	}
	for _, setting := range []string{"ip_forward", "conf/" + bridgeName + "/route_localnet"} {
		if err := os.WriteFile("/proc/sys/net/ipv4/"+setting, []byte("1"), 0); err != nil {
			return err
		}
	}
	for i, member := range plan.Members {
		if err := attach(bridge, member, i); err != nil {
			return fmt.Errorf("ligar %s: %w", member.Service, err)
		}
	}
	return firewallUp(plan)
}

func attach(bridge netlink.Link, member Member, index int) error {
	path, err := createNamespace("bindnet-" + member.Service)
	if err != nil {
		return err
	}
	namespace, err := os.Open(path)
	if err != nil {
		return err
	}
	defer namespace.Close()
	outside, inside := fmt.Sprintf("vethbn%d", index), fmt.Sprintf("vethbn%dp", index)
	pair := &netlink.Veth{LinkAttrs: netlink.LinkAttrs{Name: outside, MasterIndex: bridge.Attrs().Index}, PeerName: inside}
	if err := netlink.LinkAdd(pair); err != nil {
		return err
	}
	peer, err := netlink.LinkByName(inside)
	if err != nil {
		return err
	}
	if err := errors.Join(netlink.LinkSetNsFd(peer, int(namespace.Fd())), netlink.LinkSetUp(pair)); err != nil {
		return err
	}
	return within(namespace, func() error { return configure(member, inside) })
}

// configure corre dentro do espaço de rede do serviço.
func configure(member Member, name string) error {
	loopback, err := netlink.LinkByName("lo")
	if err != nil {
		return err
	}
	link, err := netlink.LinkByName(name)
	if err != nil {
		return err
	}
	if err := errors.Join(netlink.LinkSetUp(loopback), netlink.LinkSetName(link, "eth0")); err != nil {
		return err
	}
	address, err := netlink.ParseAddr(member.Address + "/24")
	if err != nil {
		return err
	}
	if err := errors.Join(netlink.AddrAdd(link, address), netlink.LinkSetUp(link)); err != nil {
		return err
	}
	gateway, _ := netlink.ParseAddr(bridgeIP + "/32")
	if err := netlink.RouteAdd(&netlink.Route{LinkIndex: link.Attrs().Index, Gw: gateway.IP}); err != nil {
		return err
	}
	for key, value := range member.Sysctls {
		if err := os.WriteFile("/proc/sys/"+strings.ReplaceAll(key, ".", "/"), []byte(value), 0); err != nil {
			return err
		}
	}
	return nil
}

// createNamespace cria um espaço de rede com nome, como «ip netns add».
func createNamespace(name string) (string, error) {
	path := "/run/netns/" + name
	if err := os.MkdirAll("/run/netns", 0o755); err != nil {
		return "", err
	}
	file, err := os.OpenFile(path, os.O_CREATE|os.O_EXCL, 0)
	if err != nil {
		return "", err
	}
	file.Close()
	result := make(chan error)
	go func() {
		// A linha fica presa e morre com a função: nunca volta com o espaço de rede trocado.
		runtime.LockOSThread()
		if err := unix.Unshare(unix.CLONE_NEWNET); err != nil {
			result <- err
			return
		}
		result <- unix.Mount(fmt.Sprintf("/proc/self/task/%d/ns/net", unix.Gettid()), path, "", unix.MS_BIND, "")
	}()
	return path, <-result
}

func within(namespace *os.File, action func() error) error {
	result := make(chan error)
	go func() {
		runtime.LockOSThread()
		if err := unix.Setns(int(namespace.Fd()), unix.CLONE_NEWNET); err != nil {
			result <- err
			return
		}
		result <- action()
	}()
	return <-result
}

// NetworkDown desfaz tudo; o que já não existe não é erro.
func NetworkDown() error {
	for _, hook := range hooks {
		for iptables(fmt.Sprintf(hook, "-D")) == nil {
		}
	}
	for _, action := range []string{"-F", "-X"} {
		for _, chain := range chains {
			_ = iptables(fmt.Sprintf(chain, action))
		}
	}
	if bridge, err := netlink.LinkByName(bridgeName); err == nil {
		if err := netlink.LinkDel(bridge); err != nil {
			return err
		}
	}
	namespaces, _ := filepath.Glob("/run/netns/bindnet-*")
	for _, path := range namespaces {
		_ = unix.Unmount(path, unix.MNT_DETACH)
		if err := os.Remove(path); err != nil {
			return err
		}
	}
	links, err := netlink.LinkList()
	if err != nil {
		return err
	}
	for _, link := range links {
		if strings.HasPrefix(link.Attrs().Name, "vethbn") {
			_ = netlink.LinkDel(link)
		}
	}
	return nil
}
