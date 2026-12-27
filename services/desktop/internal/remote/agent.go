// Package remote lança o agente de controle remoto (services/remote), dá-lhe os acordos que o Bindnet
// diz valerem agora e leva ao painel o que ele vê. O agente nunca recebe a sessão nem a chave do
// emparelhamento.
package remote

import (
	"context"
	"encoding/json"
	"net/http"
	"net/url"
	"sync"
	"time"

	"bindnet/desktop/internal/bindnet"
)

const (
	retry = 3 * time.Second
	// outdated: este Bindnet ainda não tem controle remoto.
	outdated   = time.Minute
	reportEach = 10 * time.Second
)

// node é um acordo válido; o resto segue como veio para o agente.
type node struct {
	id, name string
	expires  time.Time
	raw      json.RawMessage
}

// Agent mantém o processo do agente enquanto houver acordos.
type Agent struct {
	Client  *bindnet.Client
	Dir     string
	Changed func() // mudou a caixa de entrada

	mu      sync.Mutex
	nodes   []node
	process *process
	problem string
	status  json.RawMessage
	// screens é a disposição dos monitores deste computador, como veio do painel.
	screens json.RawMessage
	sends   map[string]chan progress
	next    int
	poke    chan struct{}
}

func New(client *bindnet.Client, dir string, changed func()) *Agent {
	return &Agent{Client: client, Dir: dir, Changed: changed, sends: map[string]chan progress{}, poke: make(chan struct{}, 1)}
}

// Run acompanha os acordos até ctx acabar. Sem ligação ao Bindnet valem os últimos, até à sua validade.
func (a *Agent) Run(ctx context.Context) {
	go a.supervise(ctx)
	tag := ""
	for ctx.Err() == nil {
		var answer struct {
			Tag   string            `json:"tag"`
			Nodes []json.RawMessage `json:"nodes"`
			// Screens: célula de cada monitor daqui; vai como veio para o agente.
			Screens json.RawMessage `json:"screens"`
		}
		wait, asked := time.Duration(0), time.Now()
		_, token := a.Client.Session()
		var err error
		if token != "" {
			err = a.Client.Call(ctx, http.MethodGet, "/remote-control/agent?tag="+url.QueryEscape(tag), nil, &answer)
		}
		switch {
		case token == "" || bindnet.Unauthorized(err):
			tag, wait = "", retry
			a.setNodes(nil)
		case missing(err):
			tag, wait = "", outdated
			a.setNodes(nil)
		case err != nil:
			// Pede tudo de novo quando voltar: o servidor pode ter mudado entretanto.
			tag, wait = "", retry
		default:
			// O servidor é que espera por mudanças; se responder logo com o mesmo, não se insiste.
			if answer.Tag == tag && time.Since(asked) < time.Second {
				wait = retry
			}
			tag = answer.Tag
			a.setScreens(answer.Screens)
			a.setNodes(parse(answer.Nodes))
		}
		select {
		case <-ctx.Done():
		case <-time.After(wait):
		}
	}
}
