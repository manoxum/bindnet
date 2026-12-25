package meshtunnel

import (
	"context"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"

	"bindnet/backend/internal/pairing"
)

var (
	serverNameLine = regexp.MustCompile(`(?m)(?:^|[;{}])\s*server_name\s+([^;]+);`)
	tlsListenLine  = regexp.MustCompile(`(?m)(?:^|[;{}])\s*listen\s+[^;]*\b(443|ssl)\b`)
	nginxComment   = regexp.MustCompile(`(?m)(^|\s)#.*$`)
)

// Catalog junta tudo o que este computador resolve e o nginx de borda atende:
// os sites locais (*.local.com, .local...), os servicos expostos na malha e os
// de outros Bindnets que os donos deixam repartilhar. E o que um celular
// emparelhado pode usar (ver pairing.ResolvedName).
func (s *Service) Catalog(ctx context.Context) ([]pairing.ResolvedName, error) {
	byKey := map[string]pairing.ResolvedName{}
	add := func(name pairing.ResolvedName) {
		if !strings.Contains(name.Name, ".") || !domainPattern.MatchString(name.Name) || under(name.Name, "localhost") || under(name.Name, "bindnet.internal") {
			return
		}
		if known, ok := byKey[name.Name]; ok {
			name.Subdomains, name.TLS = name.Subdomains || known.Subdomains, name.TLS || known.TLS
			if known.Kind != pairing.NameLocal {
				name.Kind = known.Kind
			}
		}
		byKey[name.Name] = name
	}
	exposed, err := loadExposedNames(ctx, s.db)
	if err != nil {
		return nil, err
	}
	for _, name := range exposed {
		add(pairing.ResolvedName{Name: name.Name, Kind: pairing.NameExposed, Subdomains: name.Subdomains, TLS: true})
	}
	remote, err := s.resharedNames(ctx)
	if err != nil {
		return nil, err
	}
	for _, name := range remote {
		add(pairing.ResolvedName{Name: name, Kind: pairing.NameMesh, Subdomains: true, TLS: true})
	}
	for _, name := range siteNames(s.root) {
		add(name)
	}
	names := make([]pairing.ResolvedName, 0, len(byKey))
	for _, name := range byKey {
		names = append(names, name)
	}
	sort.Slice(names, func(i, j int) bool { return names[i].Name < names[j].Name })
	return names, nil
}

// resharedNames sao os servicos de outros Bindnets com tunel aqui que o dono
// deixa repartilhar; sem essa permissao, o celular nao os recebe.
func (s *Service) resharedNames(ctx context.Context) ([]string, error) {
	if s.pairings == nil {
		return nil, nil
	}
	tunnels, err := listTunnels(ctx, s.db)
	if err != nil || len(tunnels) == 0 {
		return nil, err
	}
	live, err := s.pairings.Live(ctx)
	if err != nil {
		return nil, err
	}
	var names []string
	for _, p := range live {
		for _, name := range p.PeerOfferReshare {
			for _, tunnel := range tunnels {
				if pairing.PeerReshares(p, name) && under(name, tunnel.Domain) {
					names = append(names, name)
					break
				}
			}
		}
	}
	return names, nil
}

// siteNames le os server_name dos sites ativos, bloco a bloco, para saber
// quais atendem em HTTPS (os que so tem porta 80 sao pedidos em HTTP).
func siteNames(root string) []pairing.ResolvedName {
	files, _ := filepath.Glob(filepath.Join(root, "sites-enabled", "*"))
	extra, _ := filepath.Glob(filepath.Join(root, "conf.d", "*.conf"))
	var names []pairing.ResolvedName
	for _, file := range append(files, extra...) {
		data, err := readSite(root, file)
		if err != nil {
			continue
		}
		for _, block := range serverBlocks(nginxComment.ReplaceAllString(string(data), "")) {
			tls := tlsListenLine.MatchString(block)
			for _, match := range serverNameLine.FindAllStringSubmatch(block, -1) {
				for _, token := range strings.Fields(strings.ToLower(match[1])) {
					name, wildcard := strings.CutPrefix(token, "*.")
					names = append(names, pairing.ResolvedName{Name: name, Kind: pairing.NameLocal, Subdomains: wildcard, TLS: tls})
				}
			}
		}
	}
	return names
}

// readSite segue as ligacoes de sites-enabled: muitas apontam para
// /etc/nginx/..., caminho do contentor do nginx e nao do backend.
func readSite(root, file string) ([]byte, error) {
	if target, err := os.Readlink(file); err == nil {
		if rel, ok := strings.CutPrefix(target, "/etc/nginx/"); ok {
			file = filepath.Join(root, rel)
		}
	}
	return os.ReadFile(file)
}

var serverOpening = regexp.MustCompile(`(^|[\s;}])server\s*\{`)

// serverBlocks separa os blocos server { ... } contando as chavetas.
func serverBlocks(config string) []string {
	var blocks []string
	for {
		opening := serverOpening.FindStringIndex(config)
		if opening == nil {
			return blocks
		}
		config = config[opening[1]:]
		depth, end := 1, len(config)
		for i := 0; i < len(config) && depth > 0; i++ {
			switch config[i] {
			case '{':
				depth++
			case '}':
				if depth--; depth == 0 {
					end = i
				}
			}
		}
		blocks = append(blocks, config[:end])
		config = config[end:]
	}
}

// phoneNames devolve o catalogo quando ha um celular ligado a este no; sem
// nenhum, os sites do canal nao abrem nomes locais a ninguem.
func (s *Service) phoneNames(ctx context.Context) ([]gatewayName, []gatewayName, error) {
	if s.pairings == nil {
		return nil, nil, nil
	}
	live, err := s.pairings.Live(ctx)
	if err != nil {
		return nil, nil, err
	}
	for _, p := range live {
		if !p.Mobile {
			continue
		}
		catalog, err := s.Catalog(ctx)
		if err != nil {
			return nil, nil, err
		}
		names, plain := concreteNames(catalog, func(pairing.ResolvedName) bool { return true }), concreteNames(catalog, func(n pairing.ResolvedName) bool { return !n.TLS })
		return names, plain, nil
	}
	return nil, nil, nil
}

func concreteNames(catalog []pairing.ResolvedName, keep func(pairing.ResolvedName) bool) []gatewayName {
	var names []gatewayName
	for _, entry := range catalog {
		if !keep(entry) {
			continue
		}
		names = append(names, gatewayName{Name: entry.Name})
		if entry.Subdomains {
			names = append(names, gatewayName{Name: entry.Name, Subdomains: true})
		}
	}
	return names
}
