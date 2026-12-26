//go:build linux

package native

import (
	"log"
	"net"
	"net/netip"
	"strings"
	"time"

	"golang.org/x/net/dns/dnsmessage"
)

// namesAddress é onde os serviços esperam o DNS interno; os sites do nginx têm-no escrito.
const namesAddress = "127.0.0.11"

// O DNS do Bindnet e, enquanto ele não responde, um público: o mesmo que os contentores usam.
var upstreams = []string{bridgeIP + ":53", "1.1.1.1:53"}

// ServeNames responde pelos nomes dos serviços e passa o resto ao DNS do Bindnet.
func ServeNames() error {
	plan, err := loadNetwork()
	if err != nil {
		return err
	}
	listener, err := net.ListenPacket("udp", namesAddress+":53")
	if err != nil {
		return err
	}
	tcp, err := net.Listen("tcp", namesAddress+":53")
	if err != nil {
		return err
	}
	go relayTCP(tcp)
	buffer := make([]byte, 4096)
	for {
		size, client, err := listener.ReadFrom(buffer)
		if err != nil {
			return err
		}
		query := append([]byte{}, buffer[:size]...)
		go func() {
			if reply := answer(query, plan.Names); reply != nil {
				_, _ = listener.WriteTo(reply, client)
			}
		}()
	}
}

func answer(query []byte, names map[string]string) []byte {
	if reply := localAnswer(query, names); reply != nil {
		return reply
	}
	for _, upstream := range upstreams {
		connection, err := net.Dial("udp", upstream)
		if err != nil {
			continue
		}
		_ = connection.SetDeadline(time.Now().Add(3 * time.Second))
		reply := make([]byte, 65535)
		size := 0
		if _, err = connection.Write(query); err == nil {
			size, err = connection.Read(reply)
		}
		connection.Close()
		if err == nil {
			return reply[:size]
		}
	}
	return nil
}

// localAnswer devolve nil se o nome não for de um serviço.
func localAnswer(query []byte, names map[string]string) []byte {
	var message dnsmessage.Message
	if message.Unpack(query) != nil || len(message.Questions) != 1 {
		return nil
	}
	question := message.Questions[0]
	address, found := names[strings.ToLower(strings.TrimSuffix(question.Name.String(), "."))]
	if !found {
		return nil
	}
	message.Response, message.RecursionAvailable, message.Additionals = true, true, nil
	if question.Type == dnsmessage.TypeA {
		message.Answers = []dnsmessage.Resource{{
			Header: dnsmessage.ResourceHeader{Name: question.Name, Class: dnsmessage.ClassINET, TTL: 10},
			Body:   &dnsmessage.AResource{A: netip.MustParseAddr(address).As4()},
		}}
	}
	reply, err := message.Pack()
	if err != nil {
		log.Printf("resposta para %s: %v", question.Name, err)
		return nil
	}
	return reply
}
