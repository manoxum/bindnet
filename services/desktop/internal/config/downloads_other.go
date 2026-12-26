//go:build !linux

package config

import "path/filepath"

func downloadsDir(home string) string { return filepath.Join(home, "Downloads") }
