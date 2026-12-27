package vpngate

import (
	"bindnet/vpn-egress/internal/vpngate/local"
	"bindnet/vpn-egress/internal/vpngate/pool"
	"bindnet/vpn-egress/internal/vpngate/relay"
	"net/netip"
)

// Fachada: o resto do servico usa estes nomes; a implementacao vive nos subpacotes.
type (
	Server = relay.Server
	Record = pool.Record
	Pool   = pool.Pool
)

func Public(ip netip.Addr) bool { return relay.Public(ip) }

func Profile(raw string, server Server) (Server, error) { return relay.Profile(raw, server) }

func Load(path string) Pool { return pool.Load(path) }

func CountryCode(code string) string { return pool.CountryCode(code) }

func LocalProfile(raw string) (Server, error) { return local.LocalProfile(raw) }

func ReadLocal(dir string) ([]Server, error) { return local.ReadLocal(dir) }

func RefreshAccounts(dir string, feed []Server) error { return local.RefreshAccounts(dir, feed) }
