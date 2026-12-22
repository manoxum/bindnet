package localservices

import (
	"bindnet/backend/internal/nginxconf"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"
)

type site struct {
	name, upstream string
	domains        []string
	redirect       bool
}

var sites = []site{
	{"bindnet.local.com", "http://gateway:80", []string{"bindnet.local.com", "admin.bindnet.local.com"}, false},
	// Gestao do nginx: o gateway entrega este Host ao painel do Bindnet
	// (pagina Nginx), que substituiu a UI do antigo nginx-ui.
	{"nginx.local.com", "http://gateway:80", []string{"nginx.local.com"}, true},
	{"minio.local.com", "http://minio:9001", []string{"minio.local.com"}, true},
}

// legacySites sao versoes antigas geradas por este pacote que precisam
// ser trocadas: nginx.local.com apontava para a UI do nginx-ui
// (127.0.0.1:9000 dentro do proprio container), que deixou de existir.
var legacySites = []site{
	{"nginx.local.com", "http://127.0.0.1:9000", []string{"nginx.local.com"}, true},
}

// configuration usa nomes de serviço na rede privada, independentes do estágio.
func configuration(s site) string {
	var body strings.Builder
	for _, tls := range []bool{false, true} {
		body.WriteString("server {\n")
		if tls {
			fmt.Fprintf(&body, " listen 443 ssl;\n listen [::]:443 ssl;\n ssl_certificate /etc/nginx/ssl/%s/server.crt;\n ssl_certificate_key /etc/nginx/ssl/%s/server.key;\n", s.name, s.name)
		} else {
			body.WriteString(" listen 80;\n listen [::]:80;\n")
		}
		fmt.Fprintf(&body, " server_name %s;\n", strings.Join(s.domains, " "))
		if !tls && s.redirect {
			fmt.Fprintf(&body, " return 308 https://%s$request_uri;\n}\n", s.name)
			continue
		}
		fmt.Fprintf(&body, ` resolver 127.0.0.11 valid=10s ipv6=off;
 resolver_timeout 5s;
 set $service_upstream %s;
 client_max_body_size 128m;
 location / {
  proxy_pass $service_upstream;
  proxy_http_version 1.1;
  proxy_set_header Host $host;
  proxy_set_header X-Real-IP $remote_addr;
  proxy_set_header X-Forwarded-For $proxy_add_x_forwarded_for;
  proxy_set_header X-Forwarded-Proto $scheme;
  proxy_set_header Upgrade $http_upgrade;
  proxy_set_header Connection "upgrade";
  proxy_read_timeout 300s;
  proxy_buffering off;
 }
}
`, s.upstream)
	}
	return body.String()
}

var serverNames = regexp.MustCompile(`(?m)\bserver_name\s+([^;]+);`)

func conflicts(root string, s site) (bool, error) {
	// Só os sites ativos reservam um hostname; arquivos desativados são preservados.
	var paths []string
	for _, dir := range []string{"sites-enabled", "conf.d"} {
		entries, err := os.ReadDir(filepath.Join(root, dir))
		if os.IsNotExist(err) {
			continue
		}
		if err != nil {
			return false, err
		}
		for _, entry := range entries {
			if entry.IsDir() || (dir == "conf.d" && !strings.HasSuffix(entry.Name(), ".conf")) {
				continue
			}
			paths = append(paths, filepath.Join(root, dir, entry.Name()))
		}
	}
	for _, path := range paths {
		content, err := nginxconf.ReadSite(root, path)
		if os.IsNotExist(err) {
			continue // link partido no nginx-ui: o nginx tambem nao o carrega
		}
		if err != nil {
			return false, err
		}
		// Ignora comentários antes de ler server_name.
		lines := strings.Split(string(content), "\n")
		for i, line := range lines {
			lines[i] = strings.SplitN(line, "#", 2)[0]
		}
		for _, match := range serverNames.FindAllStringSubmatch(strings.Join(lines, "\n"), -1) {
			for _, existing := range strings.Fields(match[1]) {
				for _, domain := range s.domains {
					existing = strings.Trim(strings.ToLower(existing), "\"'")
					wildcard := strings.HasPrefix(existing, "*.") && strings.HasSuffix(domain, existing[1:])
					if existing == domain || wildcard {
						return true, nil
					}
				}
			}
		}
	}
	return false, nil
}

// upgradeLegacy reescreve um site que ainda tem exatamente o conteudo
// gerado por uma versao antiga; um site editado a mao e preservado.
func upgradeLegacy(root string, s site) (bool, error) {
	path := filepath.Join(root, "sites-available", s.name)
	current, err := os.ReadFile(path)
	if os.IsNotExist(err) {
		return false, nil
	}
	if err != nil {
		return false, err
	}
	for _, old := range legacySites {
		if old.name == s.name && string(current) == configuration(old) {
			if err := os.WriteFile(path, []byte(configuration(s)), 0644); err != nil {
				return false, err
			}
			return true, nil
		}
	}
	return false, nil
}

func install(root string, s site) error {
	for _, dir := range []string{"sites-available", "sites-enabled"} {
		if err := os.MkdirAll(filepath.Join(root, dir), 0755); err != nil {
			return err
		}
	}
	path := filepath.Join(root, "sites-available", s.name)
	// Um arquivo existente nunca é substituído, mesmo se foi desativado pela UI.
	file, err := os.OpenFile(path, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0644)
	if os.IsExist(err) {
		return nil
	}
	if err != nil {
		return err
	}
	_, writeErr := file.WriteString(configuration(s))
	closeErr := file.Close()
	if writeErr != nil {
		os.Remove(path)
		return writeErr
	}
	if closeErr != nil {
		os.Remove(path)
		return closeErr
	}
	// Link relativo funciona tanto no backend quanto no container Nginx.
	return os.Symlink("../sites-available/"+s.name, filepath.Join(root, "sites-enabled", s.name))
}
