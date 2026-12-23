package discover

import (
	"database/sql"
	"sync"
)

// KeyMeshMode (dns_config) liga a malha: both (padrao), receive, send ou
// off. Os emparelhamentos continuam ativos; so as rotas deixam de circular.
const KeyMeshMode = "MESH_MODE"

// meshMode diz se este no oferece servicos (send) e/ou usa os dos outros
// (receive). Valor ausente ou desconhecido vale "both".
type meshMode struct{ send, receive bool }

func parseMeshMode(value string) meshMode {
	switch value {
	case "receive":
		return meshMode{receive: true}
	case "send":
		return meshMode{send: true}
	case "off":
		return meshMode{}
	default:
		return meshMode{send: true, receive: true}
	}
}

var (
	sharedMu       sync.Mutex
	sharedSettings = map[*sql.DB]*settings{}
)

// settingsOf devolve a leitura em cache do dns_config desta base.
func settingsOf(db *sql.DB) *settings {
	sharedMu.Lock()
	defer sharedMu.Unlock()
	if sharedSettings[db] == nil {
		sharedSettings[db] = newSettings(db)
	}
	return sharedSettings[db]
}

// currentMeshMode le o modo; sem base (testes) ou sem leitura vale "both".
func currentMeshMode(db *sql.DB) meshMode {
	if db == nil {
		return parseMeshMode("")
	}
	value, _ := settingsOf(db).get(KeyMeshMode)
	return parseMeshMode(value)
}
