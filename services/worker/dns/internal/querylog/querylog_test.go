package querylog

import (
	"net"
	"strings"
	"testing"

	"github.com/miekg/dns"
)

type fakeWriter struct {
	dns.ResponseWriter
	msg *dns.Msg
}

func (f *fakeWriter) WriteMsg(m *dns.Msg) error { f.msg = m; return nil }
func (f *fakeWriter) RemoteAddr() net.Addr {
	return &net.UDPAddr{IP: net.ParseIP("192.168.15.20"), Port: 5353}
}

func TestWrapRecordsWhenEnabled(t *testing.T) {
	r := NewRecorder()
	r.enabled.Store(true)
	handler := r.Wrap("hotspot", func(w dns.ResponseWriter, m *dns.Msg) {
		Mark(w, "blocked")
		reply := new(dns.Msg)
		reply.SetRcode(m, dns.RcodeNameError)
		_ = w.WriteMsg(reply)
	})
	query := new(dns.Msg)
	query.SetQuestion("Ads.Example.com.", dns.TypeA)
	handler(&fakeWriter{}, query)

	entry := <-r.entries
	if entry.Name != "ads.example.com" || entry.Kind != "blocked" || entry.RCode != "NXDOMAIN" || entry.ClientIP != "192.168.15.20" || entry.QType != "A" {
		t.Fatalf("entrada inesperada: %+v", entry)
	}
}

func TestWrapSkipsWhenDisabled(t *testing.T) {
	r := NewRecorder()
	called := false
	handler := r.Wrap("host", func(w dns.ResponseWriter, m *dns.Msg) { called = true })
	query := new(dns.Msg)
	query.SetQuestion("example.com.", dns.TypeA)
	handler(&fakeWriter{}, query)
	if !called || len(r.entries) != 0 {
		t.Fatal("desligado deve chamar o handler sem registar")
	}
}

func TestInsertQueryPlaceholders(t *testing.T) {
	query, args := insertQuery([]Entry{{Name: "a"}, {Name: "b"}})
	if len(args) != 16 || !strings.Contains(query, "($9,$10,$11,$12,$13,$14,$15,$16)") {
		t.Fatalf("query inesperada: %s (%d args)", query, len(args))
	}
}
