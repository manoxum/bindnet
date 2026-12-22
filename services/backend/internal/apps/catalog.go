// Package apps e a integracao automatica de aplicacoes compativeis com o
// Bindnet (Integracoes -> Aplicacoes). O worker varre a rede wnet pelos
// containers com as etiquetas io.bindnet.app*; para cada aplicacao do
// catalogo com deploy e sem integracao o painel oferece "Integrar", que:
//  1. reserva <subdominio>.<zona local> (padrao local.com) e emite o
//     certificado da CA local;
//  2. cria o site no nginx de borda a apontar para o container (wnet);
//  3. se a aplicacao consome a API do Bindnet (etiqueta io.bindnet.app.pair),
//     emite um token de integracao sem expiracao (revogavel) e entrega-o a
//     aplicacao pelo seu endpoint de emparelhamento, ja pelo dominio novo.
package apps

// CatalogEntry descreve uma aplicacao conhecida.
type CatalogEntry struct {
	ID          string `json:"id"`
	Name        string `json:"name"`
	Description string `json:"description"`
	Repository  string `json:"repository"`
	// Subdomain sugerido quando o container nao declara outro.
	Subdomain string `json:"subdomain"`
	// UsesToken indica que a aplicacao recebe um token da API do Bindnet.
	UsesToken bool `json:"usesToken"`
}

// Catalog e a lista fechada de aplicacoes compativeis, por ordem de
// apresentacao. Uma aplicacao nova entra aqui e declara as etiquetas
// io.bindnet.app (id), io.bindnet.app.port, io.bindnet.app.subdomain e,
// se consumir a API, io.bindnet.app.pair no compose do seu frontend.
var Catalog = []CatalogEntry{
	{
		ID:          "kaxafirme",
		Name:        "KaxaFirme",
		Description: "Backups, restores e gestão de stacks Docker. Recebe um token do Bindnet para publicar domínios e certificados.",
		Repository:  "kaxafirme-deploy",
		Subdomain:   "kaxafirme",
		UsesToken:   true,
	},
}

func catalogEntry(id string) (CatalogEntry, bool) {
	for _, entry := range Catalog {
		if entry.ID == id {
			return entry, true
		}
	}
	return CatalogEntry{}, false
}
