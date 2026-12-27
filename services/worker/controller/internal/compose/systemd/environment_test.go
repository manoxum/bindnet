package systemd

import (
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
