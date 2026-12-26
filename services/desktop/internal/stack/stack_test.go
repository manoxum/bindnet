package stack

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"testing"
)

func TestParse(t *testing.T) {
	for details, want := range map[string]string{
		"": Absent, "migration|false|no\n": Absent,
		"backend|true|unless-stopped\nmigration|false|no\n":              Running,
		"backend|true|unless-stopped\nnginx|false|unless-stopped\n":      Partial,
		"backend|false|unless-stopped\nnginx|false|always\njob|false|no": Stopped,
	} {
		if got := parse(details); got.State != want {
			t.Errorf("%q: %s, queria %s", details, got.State, want)
		}
	}
}

// Precisa de Docker: usa um projeto Compose próprio e descartável, com a imagem de BINDNET_TEST_IMAGE.
func TestControl(t *testing.T) {
	image := os.Getenv("BINDNET_TEST_IMAGE")
	if image == "" {
		t.Skip("defina BINDNET_TEST_IMAGE para testar com o Docker")
	}
	const project = "bindnet-desktop-test"
	file := filepath.Join(t.TempDir(), "compose.yml")
	content := `services:
  job: {image: ` + image + `, entrypoint: ["true"], restart: "no", network_mode: none}
  main: {image: ` + image + `, entrypoint: ["sleep", "600"], init: true, restart: unless-stopped, network_mode: none, depends_on: {job: {condition: service_completed_successfully}}}
`
	if err := os.WriteFile(file, []byte(content), 0o600); err != nil {
		t.Fatal(err)
	}
	compose := func(arguments ...string) {
		if text, err := exec.Command("docker", append([]string{"compose", "-p", project, "-f", file}, arguments...)...).CombinedOutput(); err != nil {
			t.Fatalf("%v: %s", err, text)
		}
	}
	compose("up", "--detach", "--pull", "never")
	defer compose("down", "--timeout", "1")
	s, ctx := Stack{project}, context.Background()
	for _, step := range []struct{ action, want string }{{"stop", Stopped}, {"start", Running}, {"restart", Running}} {
		if err := s.Control(ctx, step.action); err != nil {
			t.Fatal(err)
		}
		if got := s.Read(ctx).State; got != step.want {
			t.Fatalf("depois de %s: %s", step.action, got)
		}
	}
	if s.Control(ctx, "down") == nil {
		t.Error("uma ação fora da lista foi aceite")
	}
}
