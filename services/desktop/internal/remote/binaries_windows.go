package remote

import "embed"

// O agente compilado por «make remote-agent»; sem ele o programa compila, mas não controla.
//
//go:embed all:bin/windows
var binaries embed.FS
