package gateway

import (
	"os"
	"testing"

	"bindnet/backend/internal/pairing/meshssh/records"
)

func TestValidateSSHAccount(t *testing.T) {
	good := records.SSHPeer{Offer: true, Username: "bn-x", HostUser: "deploy", StartDir: "/srv/app", Target: "10.91.0.1:22"}
	if err := ValidateAccount(good); err != nil {
		t.Fatal(err)
	}
	for name, mutate := range map[string]func(*records.SSHPeer){
		"root":      func(p *records.SSHPeer) { p.HostUser = "root" },
		"sem mapa":  func(p *records.SSHPeer) { p.HostUser = "" },
		"dir ..":    func(p *records.SSHPeer) { p.StartDir = "/srv/../etc" },
		"dir aspas": func(p *records.SSHPeer) { p.StartDir = "/srv/a'b" },
		"dir rel":   func(p *records.SSHPeer) { p.StartDir = "srv" },
		"user mau":  func(p *records.SSHPeer) { p.Username = "Bad User" },
		"alvo mau":  func(p *records.SSHPeer) { p.Target = "sem-porta" },
		"host user": func(p *records.SSHPeer) { p.HostUser = "a b" },
	} {
		bad := good
		mutate(&bad)
		if ValidateAccount(bad) == nil {
			t.Errorf("%s devia ser recusado", name)
		}
	}
}

func TestSSHPasswordHash(t *testing.T) {
	hash, err := HashPassword("abc")
	if err != nil || !checkSSHPassword(hash, "abc") || checkSSHPassword(hash, "abd") || checkSSHPassword("", "abc") {
		t.Fatal("hash/verificacao de senha incorreta")
	}
	if p, err := NewPassword(); err != nil || len(p) < 24 {
		t.Fatalf("senha gerada fraca: %q %v", p, err)
	}
}

func TestListHostUsersFiltersSystemAccounts(t *testing.T) {
	path := t.TempDir() + "/passwd"
	content := "root:x:0:0:root:/root:/bin/bash\n" +
		"daemon:x:1:1::/usr/sbin:/usr/sbin/nologin\n" +
		"zootakuxy:x:1000:1000:Z:/home/zootakuxy:/bin/bash\n" +
		"deploy:x:1001:1001::/srv/deploy:/bin/zsh\n" +
		"svc:x:1002:1002::/var/svc:/usr/sbin/nologin\n" +
		"nobody:x:65534:65534::/nonexistent:/usr/sbin/nologin\n"
	if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
		t.Fatal(err)
	}
	old := hostPasswdPath
	hostPasswdPath = path
	defer func() { hostPasswdPath = old }()
	users, available := ListHostUsers()
	if !available || len(users) != 2 || users[0].Name != "deploy" || users[1].Name != "zootakuxy" {
		t.Fatalf("so utilizadores normais com shell: %+v", users)
	}
	if known, exists := HostUserExists("root"); !known || exists {
		t.Error("root nunca pode ser mapeado")
	}
	hostPasswdPath = path + ".inexistente"
	if known, exists := HostUserExists("qualquer"); known || !exists {
		t.Error("sem lista montada, o nome escrito passa (so a validacao de formato)")
	}
}
