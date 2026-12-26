package compose

import (
	"context"
	"reflect"
	"testing"
)

func TestParseEnvironment(t *testing.T) {
	got := parseEnvironment("PATH=\"/bin\"\nSECRET=\"a\\\"b\\$c\\\\d=e\"\n\n")
	want := []string{"PATH=/bin", `SECRET=a"b$c\d=e`}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("got %q, want %q", got, want)
	}
}

// Em Docker nada muda: o comando e o mesmo "docker exec" de sempre.
func TestServiceCommandDocker(t *testing.T) {
	got := ServiceCommand(context.Background(), "abc", []string{"A=1"}, "iw", "dev").Args
	want := []string{"docker", "exec", "-e", "A=1", "abc", "iw", "dev"}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("got %q, want %q", got, want)
	}
}
