package dns

import "testing"

func TestCompatibleVersion(t *testing.T) {
	cases := []struct {
		local, remote string
		want          bool
	}{
		{"v1.0.1", "v1.4.0", true},
		{"v1.4.0", "v1.0.1", true},
		{"v1.0.1", "v2.0.0", false},
		{"v2.0.0", "v1.9.9", false},
		{"v1.0.1", "", false},
		{"v1.0.1", "latest", false},
		{"", "", true},
		{"latest", "v3.1.0", true},
	}
	for _, c := range cases {
		if got := compatibleVersion(c.local, c.remote); got != c.want {
			t.Errorf("compatibleVersion(%q, %q) = %v, esperado %v", c.local, c.remote, got, c.want)
		}
	}
}
