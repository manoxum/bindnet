package client

import (
	"errors"
	"regexp"
	"strings"
)

// Session e o que o SNX diz ao ligar.
type Session struct {
	OfficeIP string   `json:"officeIp,omitempty"`
	DNS      []string `json:"dns,omitempty"`
	Suffix   string   `json:"suffix,omitempty"`
	Timeout  string   `json:"timeout,omitempty"`
}

// UntrustedError: a impressao digital do gateway ainda nao foi confirmada, ou mudou.
type UntrustedError struct{ Fingerprint string }

func (e *UntrustedError) Error() string { return "o certificado do gateway ainda nao foi confirmado" }

// RefusedError: repetir so pioraria (senha errada, conta bloqueada).
type RefusedError struct{ Reason string }

func (e *RefusedError) Error() string { return e.Reason }

const (
	askPassword = "Please enter your password:"
	askTrust    = "Do you accept?"
	connected   = "SNX - connected."
)

var (
	fingerprintLine = regexp.MustCompile(`(?s)Root CA fingerprint:\s*(.*?)\s*Do you accept\?`)
	reasonLine      = regexp.MustCompile(`(?m)^SNX: (.+?)\s*$`)
	parameterLine   = regexp.MustCompile(`(?m)^([A-Z][A-Za-z ]+?)\s*: (.+?)\s*$`)
	refusal         = regexp.MustCompile(`(?i)denied|wrong|not allowed|authentication|password|locked|expired|unauthorized`)
)

// dialog le o que o SNX escreve e decide o que responder. O texto nunca sai daqui:
// pode conter a senha, se o terminal a repetir.
type dialog struct {
	password string
	trusted  string

	text     string
	answered int // ate onde o texto ja teve resposta
	asked    bool
	failure  error
}

// feed junta texto e devolve a resposta a escrever, se houver.
func (d *dialog) feed(chunk string) string {
	d.text += strings.ReplaceAll(chunk, "\r", "")
	fresh := d.text[d.answered:]
	switch {
	case d.failure != nil:
		return ""
	case strings.Contains(fresh, askTrust):
		d.answered = len(d.text)
		found := ""
		if match := fingerprintLine.FindStringSubmatch(fresh); match != nil {
			found = strings.Join(strings.Fields(match[1]), " ")
		}
		if found != "" && found == d.trusted {
			return "y\n"
		}
		d.failure = &UntrustedError{Fingerprint: found}
		return "n\n"
	case strings.Contains(fresh, askPassword):
		d.answered = len(d.text)
		if d.asked {
			d.failure = &RefusedError{Reason: "o gateway nao aceitou o utilizador ou a senha"}
			return ""
		}
		d.asked = true
		return d.password + "\n"
	}
	return ""
}

func (d *dialog) up() bool { return strings.Contains(d.text, connected) }

// result interpreta a conversa terminada. O codigo de saida do SNX e sempre 0.
func (d *dialog) result() (Session, error) {
	if d.failure != nil {
		return Session{}, d.failure
	}
	if !d.up() {
		matches := reasonLine.FindAllStringSubmatch(d.text, -1)
		if len(matches) == 0 {
			return Session{}, errors.New("o SNX terminou sem dizer porque")
		}
		reason := matches[len(matches)-1][1]
		if d.password != "" {
			reason = strings.ReplaceAll(reason, d.password, "***")
		}
		if refusal.MatchString(reason) {
			return Session{}, &RefusedError{Reason: reason}
		}
		return Session{}, errors.New(reason)
	}
	var session Session
	for _, line := range parameterLine.FindAllStringSubmatch(d.text[strings.Index(d.text, connected):], -1) {
		switch name, value := line[1], line[2]; {
		case name == "Office Mode IP":
			session.OfficeIP = value
		case strings.HasSuffix(name, "DNS Server"):
			session.DNS = append(session.DNS, value)
		case name == "DNS Suffix":
			session.Suffix = value
		case name == "Timeout":
			session.Timeout = value
		}
	}
	return session, nil
}
