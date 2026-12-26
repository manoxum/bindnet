//go:build linux

package native

import (
	"encoding/json"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"golang.org/x/net/dns/dnsmessage"
)

const sample = `{"services":{
 "docker-host-config":{"network_mode":null},
 "postgres":{"networks":{"proxy":{"ipv4_address":"10.91.0.10"}},"volumes":[{"type":"volume","source":"postgres_data","target":"/data"}],
  "healthcheck":{"test":["CMD-SHELL","pg_isready -U ${POSTGRES_USER:-bindnet}"]}},
 "migration":{"restart":"no","networks":{"proxy":null},"depends_on":{"postgres":{"condition":"service_healthy"}},"environment":{"URL":"x:${PASSWORD}@y"}},
 "nginx":{"networks":{"proxy":null,"wnet":{"aliases":["${STAGE:-main}.nginx.wnet"]}},"ports":[{"published":"80","target":80},"10.91.0.1:${BACKEND_PORT:-8090}:8090"],
  "depends_on":{"migration":{"condition":"service_completed_successfully"}},"env_file":[{"path":"/home/alguem/.env"}]},
 "worker":{"network_mode":"host","privileged":true,"volumes":[{"source":"/var/run/docker.sock","target":"/var/run/docker.sock"},{"source":"/home/alguem","target":"/workspace"},{"source":"/run/dbus","target":"/run/dbus"}]}
}}`

func generate(t *testing.T) (map[string]string, Network) {
	t.Helper()
	manifest := Manifest{Version: "v1", Images: map[string]Image{}}
	if err := json.Unmarshal([]byte(sample), &manifest.Compose); err != nil {
		t.Fatal(err)
	}
	manifest.Compose = manifest.Compose.Portable()
	// O que vai no pacote tem de poder ser lido de volta.
	data, err := json.Marshal(manifest.Compose)
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(data), "alguem") {
		t.Fatalf("o pacote leva caminhos desta máquina: %s", data)
	}
	manifest.Compose = Compose{}
	if err := json.Unmarshal(data, &manifest.Compose); err != nil {
		t.Fatal(err)
	}
	root := t.TempDir()
	if err := os.MkdirAll(filepath.Join(root, "bin"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(root, "bin/serve"), nil, 0o755); err != nil {
		t.Fatal(err)
	}
	for _, name := range manifest.Names() {
		manifest.Images[name] = Image{Root: name, Cmd: []string{"serve", "a b", "$x"}, Env: []string{"PATH=/bin"}}
	}
	env := map[string]string{"PASSWORD": `a"$b`}
	network, err := Plan(manifest, env)
	if err != nil {
		t.Fatal(err)
	}
	files, err := Generator{manifest, env, network, func(string) string { return root }}.Files()
	if err != nil {
		t.Fatal(err)
	}
	return files, network
}

func expect(t *testing.T, text string, wanted ...string) {
	t.Helper()
	for _, line := range wanted {
		if !strings.Contains(text, line) {
			t.Errorf("falta %q em:\n%s", line, text)
		}
	}
}

func TestUnits(t *testing.T) {
	files, _ := generate(t)
	expect(t, files[UnitDir+"/bindnet-postgres.service"], `ExecStart="/bin/serve" "a b" "$$x"`,
		"BindPaths="+StateDir+"/volumes/postgres_data:/data", "NetworkNamespacePath=/run/netns/bindnet-postgres", "PrivateDevices=yes")
	expect(t, files[UnitDir+"/bindnet-migration.service"], "Type=oneshot", "Wants=bindnet-postgres.service", "Requires=bindnet-ready@postgres.service")
	expect(t, files[UnitDir+"/bindnet-nginx.service"], "Requires=bindnet-migration.service", "Restart=always")
	expect(t, files[ConfigDir+"/services/migration.env"], `URL="x:a\"\$b@y"`)
	if pairs := parseEnvironment(files[ConfigDir+"/services/migration.env"]); !slices.Contains(pairs, `URL=x:a"$b@y`) {
		t.Errorf("o ambiente não volta igual: %q", pairs)
	}
	expect(t, files[ConfigDir+"/services/worker.env"], `BINDNET_RUNTIME="native"`)
	worker := files[UnitDir+"/bindnet-worker.service"]
	expect(t, worker, "BindPaths=/run/dbus:/run/dbus")
	if strings.Contains(worker, "docker.sock") || strings.Contains(worker, "NetworkNamespacePath") || strings.Contains(worker, "CapabilityBoundingSet") {
		t.Errorf("worker mal convertido:\n%s", worker)
	}
	if _, found := files[UnitDir+"/bindnet-docker-host-config.service"]; found {
		t.Error("docker-host-config só serve o Docker")
	}
}

func TestHealthCommand(t *testing.T) {
	command, err := healthCommand([]string{"CMD-SHELL", "check -a $$KEY ${USER:-bindnet}"}, nil)
	if err != nil || strings.Join(command, "|") != "/bin/sh|-c|check -a $KEY bindnet" {
		t.Errorf("verificação errada: %v %v", command, err)
	}
	if _, err := healthCommand(nil, nil); err == nil {
		t.Error("sem verificação devia ser erro")
	}
}

func TestNetwork(t *testing.T) {
	_, network := generate(t)
	if network.Names["postgres"] != "10.91.0.10" || network.Names["main.nginx.wnet"] != network.Names["nginx"] || network.Names["worker"] != "" {
		t.Errorf("nomes errados: %v", network.Names)
	}
	var rules strings.Builder
	for _, rule := range network.rules() {
		rules.WriteString(strings.Join(rule, " ") + "\n")
	}
	expect(t, rules.String(), "-m addrtype --dst-type LOCAL -p tcp --dport 80 -j DNAT --to-destination "+network.Names["nginx"]+":80",
		"-d 10.91.0.1/32 -p tcp --dport 8090 -j DNAT")
}

func TestExpand(t *testing.T) {
	env := map[string]string{"A": "1", "EMPTY": ""}
	for text, wanted := range map[string]string{
		"${A}": "1", "${EMPTY:-x}": "x", "${B:-${A}/y}/z": "1/y/z", "$$A": "$A", "${B}": "", "p$": "p$",
	} {
		if got := Expand(text, env); got != wanted {
			t.Errorf("%s: %q em vez de %q", text, got, wanted)
		}
	}
}

func TestLocalAnswer(t *testing.T) {
	ask := func(name string, kind dnsmessage.Type) *dnsmessage.Message {
		query := dnsmessage.Message{Header: dnsmessage.Header{ID: 7}, Questions: []dnsmessage.Question{
			{Name: dnsmessage.MustNewName(name), Type: kind, Class: dnsmessage.ClassINET}}}
		packed, err := query.Pack()
		if err != nil {
			t.Fatal(err)
		}
		reply := localAnswer(packed, map[string]string{"backend": "10.91.0.40"})
		if reply == nil {
			return nil
		}
		var message dnsmessage.Message
		if err := message.Unpack(reply); err != nil {
			t.Fatal(err)
		}
		return &message
	}
	if reply := ask("Backend.", dnsmessage.TypeA); reply == nil || reply.ID != 7 || len(reply.Answers) != 1 {
		t.Errorf("resposta A errada: %v", reply)
	}
	// Sem IPv6 a resposta é vazia, não «não existe»: senão o nginx desistia do nome.
	if reply := ask("backend.", dnsmessage.TypeAAAA); reply == nil || reply.RCode != dnsmessage.RCodeSuccess || len(reply.Answers) != 0 {
		t.Errorf("resposta AAAA errada: %v", reply)
	}
	if ask("example.com.", dnsmessage.TypeA) != nil {
		t.Error("um nome de fora não é nosso")
	}
}

func TestParseStates(t *testing.T) {
	states := parseStates("Type=exec\nId=bindnet-worker.service\nActiveState=active\nSubState=running\n\nType=oneshot\nId=bindnet-migration.service\nActiveState=active\nSubState=exited\n\n" +
		"Type=simple\nId=bindnet-names@nginx.service\nActiveState=active\nSubState=running\n\nType=exec\nId=bindnet-redis.service\nActiveState=failed\nSubState=failed\n")
	if len(states) != 2 || !states[0].Running || states[1].Name != "redis" || states[1].Running {
		t.Errorf("estados errados: %+v", states)
	}
}
