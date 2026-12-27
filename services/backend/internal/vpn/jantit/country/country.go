// Package country deduz o país de um servidor do Jantit.
package country

import (
	"strings"
)

// Of devolve o código ISO (2 letras) do país: o indicado pelo operador, se
// válido, ou o prefixo do servidor («ca1» → CA), como o Jantit nomeia os servidores.
func Of(country, server string) string {
	letters := func(text string) bool {
		return len(text) >= 2 && text[0]|0x20 >= 'a' && text[0]|0x20 <= 'z' && text[1]|0x20 >= 'a' && text[1]|0x20 <= 'z'
	}
	code := ""
	switch {
	case len(country) == 2 && letters(country):
		code = country
	case letters(server):
		code = server[:2]
	}
	code = strings.ToUpper(code)
	if code == "UK" {
		return "GB"
	}
	return code
}
