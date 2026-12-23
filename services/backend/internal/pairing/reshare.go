package pairing

// Repartilha (saltos A->B->C): ao oferecer um servico, o dono (C) decide se o
// consumidor (B) o pode repartilhar a um terceiro (A). OfferReshare e o
// subconjunto da oferta que o consumidor pode repartilhar; sem permissao, o
// terceiro precisa do seu proprio emparelhamento com o dono.

// cleanReshare normaliza a lista e deixa so os nomes cobertos pela oferta.
func cleanReshare(reshare, offered []string) ([]string, error) {
	cleaned, err := cleanServices(reshare)
	if err != nil {
		return nil, err
	}
	kept := []string{}
	for _, name := range cleaned {
		if coveredBy(name, offered) {
			kept = append(kept, name)
		}
	}
	return kept, nil
}

// PeerReshares informa se o outro no deixa este repartilhar name.
func PeerReshares(p Pairing, name string) bool {
	return p.PeerOfferEnabled && coveredBy(name, p.PeerOfferReshare)
}
