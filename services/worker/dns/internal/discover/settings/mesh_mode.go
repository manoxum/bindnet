package settings

import (
	"database/sql"
	"sync"
)

// KeyMeshMode (dns_config) liga a malha: both (padrao), receive, send ou
// off. Os emparelhamentos continuam ativos; so as rotas deixam de circular.
const KeyMeshMode = "MESH_MODE"

// MeshMode diz se este no oferece servicos (send) e/ou usa os dos outros
// (receive). Valor ausente ou desconhecido vale "both".
type MeshMode struct{ Send, Receive bool }

func parseMeshMode(value string) MeshMode {
	switch value {
	case "receive":
		return MeshMode{Receive: true}
	case "send":
		return MeshMode{Send: true}
	case "off":
		return MeshMode{}
	default:
		return MeshMode{Send: true, Receive: true}
	}
}

var (
	sharedMu       sync.Mutex
	sharedSettings = map[*sql.DB]*Settings{}
)

// Of devolve a leitura em cache do dns_config desta base.
func Of(db *sql.DB) *Settings {
	sharedMu.Lock()
	defer sharedMu.Unlock()
	if sharedSettings[db] == nil {
		sharedSettings[db] = New(db)
	}
	return sharedSettings[db]
}

// CurrentMeshMode le o modo; sem base (testes) ou sem leitura vale "both".
func CurrentMeshMode(db *sql.DB) MeshMode {
	if db == nil {
		return parseMeshMode("")
	}
	value, _ := Of(db).get(KeyMeshMode)
	return parseMeshMode(value)
}
