// Package querylog grava as consultas DNS para o painel (Consultas DNS).
// Desligado por omissao (dns_query_log_config.enabled); ligado, cada
// consulta vira uma entrada num canal com buffer, gravada em lotes no
// Postgres - o caminho quente nunca espera pelo banco: com o buffer cheio,
// a entrada e descartada.
package querylog

import (
	"net"
	"strings"
	"sync/atomic"
	"time"

	"github.com/miekg/dns"
)

// Entry e uma consulta registada.
type Entry struct {
	At         time.Time
	ClientIP   string
	View       string
	Name       string
	QType      string
	RCode      string
	Kind       string
	DurationMS int
}

// Recorder recebe entradas dos handlers e entrega-as ao writer.
type Recorder struct {
	enabled atomic.Bool
	entries chan Entry
	dropped atomic.Int64
}

func NewRecorder() *Recorder {
	return &Recorder{entries: make(chan Entry, 4096)}
}

// recordingWriter captura o rcode da resposta e a classificacao marcada
// pelo handler (Mark).
type recordingWriter struct {
	dns.ResponseWriter
	rcode int
	wrote bool
	kind  string
}

func (w *recordingWriter) WriteMsg(m *dns.Msg) error {
	w.rcode, w.wrote = m.Rcode, true
	return w.ResponseWriter.WriteMsg(m)
}

// Mark classifica a consulta (local, mesh, public, blocked). Sem efeito
// quando o registo esta desligado (writer nao embrulhado).
func Mark(w dns.ResponseWriter, kind string) {
	if rw, ok := w.(*recordingWriter); ok {
		rw.kind = kind
	}
}

// Wrap embrulha o handler de uma view. Desligado, chama o handler direto.
func (r *Recorder) Wrap(view string, next dns.HandlerFunc) dns.HandlerFunc {
	return func(w dns.ResponseWriter, msg *dns.Msg) {
		if r == nil || !r.enabled.Load() || len(msg.Question) != 1 {
			next(w, msg)
			return
		}
		start := time.Now()
		rw := &recordingWriter{ResponseWriter: w}
		next(rw, msg)
		question := msg.Question[0]
		entry := Entry{
			At:         start,
			ClientIP:   clientIP(w.RemoteAddr()),
			View:       view,
			Name:       strings.TrimSuffix(strings.ToLower(question.Name), "."),
			QType:      dns.TypeToString[question.Qtype],
			RCode:      dns.RcodeToString[rw.rcode],
			Kind:       classify(rw),
			DurationMS: int(time.Since(start).Milliseconds()),
		}
		select {
		case r.entries <- entry:
		default:
			r.dropped.Add(1)
		}
	}
}

func classify(rw *recordingWriter) string {
	if rw.kind != "" {
		return rw.kind
	}
	if rw.wrote && rw.rcode == dns.RcodeNameError {
		return "nxdomain"
	}
	return "local"
}

func clientIP(addr net.Addr) string {
	if addr == nil {
		return ""
	}
	if host, _, err := net.SplitHostPort(addr.String()); err == nil {
		return host
	}
	return addr.String()
}
