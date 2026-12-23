package dns

import (
	"os"
	"strconv"
	"strings"
)

// localVersion e a versao deste Bindnet (BINDNET_VERSION).
func localVersion() string { return os.Getenv("BINDNET_VERSION") }

// majorVersion devolve a versao maior de "v1.2.3" / "1.2"; ok=false se nao
// for uma versao numerada (ex.: "latest", "dev" ou vazia).
func majorVersion(version string) (int, bool) {
	version = strings.TrimPrefix(strings.TrimSpace(version), "v")
	major, _, _ := strings.Cut(version, ".")
	value, err := strconv.Atoi(major)
	return value, err == nil
}

// compatibleVersion diz se um Bindnet encontrado na busca serve para
// emparelhar com este: a mesma versao maior, seja a dele mais nova ou mais
// antiga. Um Bindnet que nao anuncia versao (anterior a este controlo) nao e
// compativel; se este proprio no nao tem versao numerada nao ha com que
// comparar e todos servem.
func compatibleVersion(local, remote string) bool {
	mine, ok := majorVersion(local)
	if !ok {
		return true
	}
	theirs, ok := majorVersion(remote)
	return ok && theirs == mine
}
