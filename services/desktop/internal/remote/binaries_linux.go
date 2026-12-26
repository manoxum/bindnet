package remote

import "embed"

// O agente compilado por «make remote-agent»; sem ele o programa compila, mas não controla.
//
//go:embed all:bin/linux
var binaries embed.FS
