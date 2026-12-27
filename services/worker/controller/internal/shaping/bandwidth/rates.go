package bandwidth

import "strconv"

// noLimitCeilMbps e o teto nominal da classe pai 1:1 (sempre fixo -
// nao ha mais teto global configuravel, so por dispositivo/perfil) e o
// usado quando um dispositivo nao tem taxa Mbps configurada - alto o
// bastante para nunca ser o fator limitante num hotspot domestico
// real, mas mantendo a hierarquia HTB sempre presente (evita ter que
// criar/destruir qdiscs condicionalmente a cada mudanca de
// configuracao).
const noLimitCeilMbps = 10000

// minGuaranteedMbps e a taxa minima garantida (rate) de qualquer
// classe HTB dedicada - o "ceil" e que impõe o teto real configurado
// pelo admin; o "rate" so evita inanicao total sob contencao.
const minGuaranteedMbps = 1

// rateUnitMbit e o default usado internamente (teto nominal
// noLimitCeilMbps, rate minimo garantido) - nao vem do admin, entao
// nao precisa das outras 5 unidades que a API aceita.
const rateUnitMbit = "mbit"

// guaranteedRate devolve o "rate" (piso garantido) da classe HTB
// dedicada de um dispositivo: minGuaranteedMbps, exceto quando o teto
// (ceil) configurado pelo admin e menor que isso - HTB exige rate <=
// ceil na mesma classe (confirmado pela doc do tc), entao nesses
// casos (qualquer limite abaixo de 1 Mbit/s, ex.: os 25 kbyte/s de um
// perfil "convidado") o piso garantido vira o proprio teto, sem
// inflar a garantia acima do que o admin permitiu.
func guaranteedRate(ceilValue float64, ceilUnit string) (float64, string) {
	if bitsPerSecond(ceilValue, ceilUnit) < bitsPerSecond(minGuaranteedMbps, rateUnitMbit) {
		return ceilValue, ceilUnit
	}
	return minGuaranteedMbps, rateUnitMbit
}

// bitsPerSecond converte um valor+unidade da API (mesmas unidades de
// tcRateSuffix) pra bits/s, usando prefixo decimal (SI) igual ao tc -
// so serve pra comparar taxas de unidades diferentes, nunca e passado
// direto pro tc (rate/tcRateSuffix continuam usando o valor+unidade
// originais).
func bitsPerSecond(value float64, unit string) float64 {
	switch unit {
	case "kbit":
		return value * 1_000
	case "gbit":
		return value * 1_000_000_000
	case "kbyte":
		return value * 1_000 * 8
	case "mbyte":
		return value * 1_000_000 * 8
	case "gbyte":
		return value * 1_000_000_000 * 8
	default: // "mbit" e qualquer valor vazio/desconhecido (mesmo default de tcRateSuffix)
		return value * 1_000_000
	}
}

// tcRateSuffix traduz a unidade da API (kbit/mbit/gbit em bits/s,
// kbyte/mbyte/gbyte em bytes/s) para o sufixo que o tc entende - tc
// usa kbit/mbit/gbit para bits/s e kbps/mbps/gbps (nome confuso, mas e
// assim que a ferramenta distingue) para bytes/s.
func tcRateSuffix(unit string) string {
	switch unit {
	case "kbyte":
		return "kbps"
	case "mbyte":
		return "mbps"
	case "gbyte":
		return "gbps"
	case "kbit", "gbit":
		return unit
	default:
		return "mbit"
	}
}

// rate monta o argumento de taxa do tc (ex.: "100mbit", "500kbps",
// "17.5kbps") a partir do valor digitado pelo admin e da unidade
// escolhida na UI - o valor pode ser fracionario, e o tc parseia
// decimal no argumento de taxa (get_rate/strtod do iproute2).
//
// FormatFloat com 'f' (nunca 'g'/%v) porque so o formato decimal puro e
// aceito pelo tc: 'g' vira notacao cientifica a partir de 1e21 ("1e+21"),
// e o parser do tc pararia no "e". A precisao -1 usa o minimo de digitos
// que reproduz o float exato, entao valor inteiro sai sem casa decimal
// ("100mbit", nao "100.000000mbit").
func rate(value float64, unit string) string {
	return strconv.FormatFloat(value, 'f', -1, 64) + tcRateSuffix(unit)
}
