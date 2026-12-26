//go:build linux

package native

import (
	"io"
	"net"
	"time"
)

// relayTCP passa adiante as respostas que não cabem em UDP; os nomes internos cabem sempre.
func relayTCP(listener net.Listener) {
	for {
		client, err := listener.Accept()
		if err != nil {
			return
		}
		go func() {
			defer client.Close()
			for _, upstream := range upstreams {
				server, err := net.DialTimeout("tcp", upstream, 3*time.Second)
				if err != nil {
					continue
				}
				defer server.Close()
				deadline := time.Now().Add(15 * time.Second)
				_, _ = client.SetDeadline(deadline), server.SetDeadline(deadline)
				go func() { _, _ = io.Copy(server, client) }()
				_, _ = io.Copy(client, server)
				return
			}
		}()
	}
}
