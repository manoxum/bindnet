package settings

import (
	"context"
	"database/sql"
	"log"
	"strings"
	"time"
	_ "time/tzdata" // fusos IANA embutidos: a imagem pode nao ter /usr/share/zoneinfo
)

// DefaultTimezone e usado enquanto o setup inicial nao escolheu outro.
const DefaultTimezone = "UTC"

// Timezone devolve o fuso horario configurado (ou DefaultTimezone).
func Timezone(ctx context.Context, db *sql.DB) string {
	value, err := Get(ctx, db, KeyTimezone)
	if err != nil || value == "" {
		return DefaultTimezone
	}
	return value
}

// ValidTimezone confirma que o nome existe na base IANA do container.
func ValidTimezone(name string) bool {
	if name == "" || len(name) > 64 || strings.ContainsAny(name, " \\") || strings.Contains(name, "..") || strings.HasPrefix(name, "/") {
		return false
	}
	_, err := time.LoadLocation(name)
	return err == nil
}

// ApplyTimezone ajusta time.Local do processo ao fuso configurado.
func ApplyTimezone(ctx context.Context, db *sql.DB) {
	name := Timezone(ctx, db)
	location, err := time.LoadLocation(name)
	if err != nil {
		log.Printf("[backend] fuso horario %q invalido, mantendo %s: %v", name, time.Local, err)
		return
	}
	time.Local = location
	log.Printf("[backend] fuso horario de operacao: %s", name)
}
