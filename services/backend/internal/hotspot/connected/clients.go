// Package connected le do worker os clientes ligados agora ao hotspot.
package connected

import (
	"context"
	"net/http"
	"net/url"

	"bindnet/backend/internal/workerapi"
)

type Client struct {
	MAC       string `json:"mac"`
	IP        string `json:"ip"`
	Hostname  string `json:"hostname"`
	SignalDBM *int   `json:"signalDbm,omitempty"`
}

// List busca a lista de clientes conectados agora, com
// os MACs ja normalizados - usada tanto pelo loop de reconciliacao
// quanto por IPOf.
func List(ctx context.Context, worker *workerapi.Client, iface string) ([]Client, error) {
	var clients []Client
	if err := worker.Call(ctx, http.MethodGet, "/hotspot/clients?interface="+url.QueryEscape(iface), nil, &clients); err != nil {
		return nil, err
	}
	for i, client := range clients {
		if normalized, err := NormalizeMAC(client.MAC); err == nil {
			clients[i].MAC = normalized
		}
	}
	return clients, nil
}

// IPOf procura o IP atual de um MAC entre os clientes
// conectados agora - devolve found=false se o dispositivo nao estiver
// conectado (nesse caso nao ha nada pra aplicar ao vivo ainda; o
// proximo ciclo de reconciliacao cuida disso quando ele aparecer).
func IPOf(ctx context.Context, worker *workerapi.Client, iface, mac string) (ip string, found bool) {
	clients, err := List(ctx, worker, iface)
	if err != nil {
		return "", false
	}
	for _, client := range clients {
		if client.MAC == mac {
			return client.IP, true
		}
	}
	return "", false
}
