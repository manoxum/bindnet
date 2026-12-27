package peers

import (
	"testing"
)

func TestCompatibleVersion(t *testing.T) {
	cases := []struct {
		name                                             string
		localVersion, localMin, remoteVersion, remoteMin string
		want                                             bool
	}{
		{"remoto mais novo, ainda recua ate o meu", "v1.2.0", "v1.0.0", "v1.5.0", "v1.1.0", true},
		{"remoto mais novo, ja nao recua ate mim", "v1.2.0", "v1.0.0", "v1.5.0", "v1.3.0", false},
		{"remoto mais antigo, acima do meu minimo", "v1.5.0", "v1.1.0", "v1.2.0", "v1.0.0", true},
		{"remoto mais antigo, abaixo do meu minimo", "v1.5.0", "v1.3.0", "v1.2.0", "v1.0.0", false},
		{"versoes iguais", "v1.0.1", "v1.0.1", "v1.0.1", "v1.0.1", true},
		{"quatro segmentos", "v1.0.1", "v1.0.0.1", "v1.0.0.1", "v1.0.0.1", true},
		{"sem versao anunciada", "v1.0.1", "v1.0.1", "", "", false},
		{"versao nao numerada do remoto", "v1.0.1", "v1.0.1", "latest", "", false},
		{"sem minimo remoto conta como a propria versao", "v1.2.0", "v1.0.0", "v1.5.0", "", false},
		{"minimo acima da propria versao conta como a propria versao", "v0.1.0", "v1.0.1", "v0.1.0", "v1.0.1", true},
		{"este no sem versao numerada", "latest", "", "v3.1.0", "v3.0.0", true},
	}
	for _, c := range cases {
		if got := compatibleVersion(c.localVersion, c.localMin, c.remoteVersion, c.remoteMin); got != c.want {
			t.Errorf("%s: = %v, esperado %v", c.name, got, c.want)
		}
	}
}
