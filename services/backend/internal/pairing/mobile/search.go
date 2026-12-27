package mobile

import (
	"context"
	"errors"

	"bindnet/backend/internal/pairing/model"
	"bindnet/backend/internal/pairing/protocol"
)

// PhonePort e a porta onde o app atende enquanto pode ser encontrado.
const PhonePort = "8532"

// phoneSearchRounds: com o Wi-Fi em poupanca de energia, um celular demora por
// vezes mais de 2 s a responder e uma volta so (0,7 s por endereco, cerca de
// 3 s no total) nao o apanha. Cinco voltas cabem no prazo do painel (30 s).
const phoneSearchRounds = 5

// DialPort e a porta usada nos pedidos (trocada nos testes).
var DialPort = PhonePort

// SetPhoneLocator liga a busca de celulares na rede (ver cmd/backend).
func (s *Phones) SetPhoneLocator(locate model.Locator) { s.locate = locate }

// SearchPhones procura os celulares com o app aberto a espera de computador.
func (s *Phones) SearchPhones(ctx context.Context) ([]model.Found, error) {
	if s.locate == nil {
		return nil, errors.New("busca na rede indisponível")
	}
	// O mesmo celular pode aparecer por duas redes ou voltas: conta uma vez.
	seen, phones := map[string]bool{}, []model.Found{}
	for round := 1; round <= phoneSearchRounds; round++ {
		found, err := s.locate(ctx)
		if err != nil {
			if len(phones) > 0 {
				break
			}
			return nil, err
		}
		for _, phone := range found {
			if !protocol.FingerprintPattern.MatchString(phone.Fingerprint) || seen[phone.Fingerprint] {
				continue
			}
			seen[phone.Fingerprint] = true
			phone.NodeName = model.CleanName(phone.NodeName)
			phones = append(phones, phone)
		}
		// Uma volta a mais depois do primeiro, para apanhar outros.
		if len(phones) > 0 && round > 1 {
			break
		}
	}
	return phones, nil
}
