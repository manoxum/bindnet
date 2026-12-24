package jantit

import "testing"

func TestCountryOf(t *testing.T) {
	for _, c := range []struct{ country, server, want string }{
		{"ca", "ca1", "CA"}, {"", "us3", "US"}, {"", "uk2", "GB"}, {"UK", "x", "GB"},
		{"canada", "sg1", "SG"}, {"", "1x", ""}, {"", "", ""},
	} {
		if got := CountryOf(c.country, c.server); got != c.want {
			t.Errorf("CountryOf(%q,%q) = %q, quer %q", c.country, c.server, got, c.want)
		}
	}
}
