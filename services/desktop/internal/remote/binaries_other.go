//go:build !linux && !windows

package remote

import "embed"

// Ainda não há agente para este sistema.
var binaries embed.FS
