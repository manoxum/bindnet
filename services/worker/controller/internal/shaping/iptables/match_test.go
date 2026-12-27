package iptables

import "testing"

func TestParseIptablesComment(t *testing.T) {
	if c := ParseComment(`"bniso:drop" -j DROP`); c != "bniso:drop" {
		t.Fatalf("comment = %q, esperado bniso:drop", c)
	}
}

func TestIsValidPortList(t *testing.T) {
	valid := []string{"80", "80,443", "8000-8100", "53,80,443,1000-2000"}
	for _, v := range valid {
		if !IsValidPortList(v) {
			t.Fatalf("%q deveria ser valido", v)
		}
	}
	invalid := []string{"", "0", "70000", "80-", "abc", "80,,443"}
	for _, v := range invalid {
		if IsValidPortList(v) {
			t.Fatalf("%q deveria ser invalido", v)
		}
	}
}
