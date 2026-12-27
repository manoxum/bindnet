// Package catalog e a lista fechada de aplicacoes compativeis com o Bindnet.
package catalog

// Entry descreve uma aplicacao conhecida.
type Entry struct {
	ID          string `json:"id"`
	Name        string `json:"name"`
	Description string `json:"description"`
	Repository  string `json:"repository"`
	// Subdomain sugerido quando o container nao declara outro.
	Subdomain string `json:"subdomain"`
	// UsesToken indica que a aplicacao recebe um token da API do Bindnet.
	UsesToken bool `json:"usesToken"`
}

// All e a lista fechada de aplicacoes compativeis, por ordem de
// apresentacao. Uma aplicacao nova entra aqui e declara as etiquetas
// io.bindnet.app (id), io.bindnet.app.port, io.bindnet.app.subdomain e,
// se consumir a API, io.bindnet.app.pair no compose do seu frontend.
var All = []Entry{
	{
		ID:          "kaxafirme",
		Name:        "KaxaFirme",
		Description: "Backups, restores e gestão de stacks Docker. Recebe um token do Bindnet para publicar domínios e certificados.",
		Repository:  "kaxafirme-deploy",
		Subdomain:   "kaxafirme",
		UsesToken:   true,
	},
}

func Find(id string) (Entry, bool) {
	for _, entry := range All {
		if entry.ID == id {
			return entry, true
		}
	}
	return Entry{}, false
}
