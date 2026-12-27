package peers

import (
	"os"
	"strconv"
	"strings"
)

// localVersion e a versao deste Bindnet (BINDNET_VERSION).
func localVersion() string { return os.Getenv("BINDNET_VERSION") }

// localMinCompatible e a versao mais antiga com que este build interopera
// (BINDNET_MIN_COMPATIBLE; ver docs/SoT/compatibility.md).
func localMinCompatible() string { return os.Getenv("BINDNET_MIN_COMPATIBLE") }

// parseVersion le "v1.2.3" (ou "1.2", "v1.0.0.1") como numeros; ok=false se
// nao for uma versao numerada (ex.: "latest", "dev" ou vazia).
func parseVersion(version string) ([]int, bool) {
	version = strings.TrimPrefix(strings.TrimSpace(version), "v")
	if version == "" {
		return nil, false
	}
	parts := strings.Split(version, ".")
	numbers := make([]int, len(parts))
	for i, part := range parts {
		value, err := strconv.Atoi(part)
		if err != nil || value < 0 {
			return nil, false
		}
		numbers[i] = value
	}
	return numbers, true
}

// compareVersions devolve -1, 0 ou 1; segmentos em falta contam como 0.
func compareVersions(a, b []int) int {
	for i := 0; i < len(a) || i < len(b); i++ {
		var x, y int
		if i < len(a) {
			x = a[i]
		}
		if i < len(b) {
			y = b[i]
		}
		if x != y {
			if x < y {
				return -1
			}
			return 1
		}
	}
	return 0
}

// cappedMin devolve o minimo anunciado, nunca acima da propria versao (um
// no nao pode ser incompativel consigo mesmo por um minimo mal configurado);
// sem minimo valido conta como a propria versao.
func cappedMin(min string, version []int) []int {
	parsed, ok := parseVersion(min)
	if !ok || compareVersions(parsed, version) > 0 {
		return version
	}
	return parsed
}

// compatibleVersion diz se um Bindnet da busca serve para emparelhar com
// este. Cada lado anuncia a sua versao e a mais antiga com que interopera
// (min); so serve se a versao de cada um alcanca o minimo do outro, seja a
// dele mais nova ou mais antiga. Um Bindnet sem versao anunciada (anterior a
// este controlo) nao serve; sem minimo anunciado conta como o minimo ser a
// propria versao. Se este no nao tem versao numerada (latest, dev) nao ha com
// que comparar e todos servem.
func compatibleVersion(localVersion, localMin, remoteVersion, remoteMin string) bool {
	mine, ok := parseVersion(localVersion)
	if !ok {
		return true
	}
	theirs, ok := parseVersion(remoteVersion)
	if !ok {
		return false
	}
	myMin := cappedMin(localMin, mine)
	theirMin := cappedMin(remoteMin, theirs)
	return compareVersions(theirs, myMin) >= 0 && compareVersions(mine, theirMin) >= 0
}
