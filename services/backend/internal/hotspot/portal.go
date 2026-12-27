package hotspot

import (
	"database/sql"

	"bindnet/backend/internal/audit"
	"bindnet/backend/internal/hotspot/portal"
	"bindnet/backend/internal/workerapi"
)

// Portal da ao telemovel emparelhado o mesmo portal do cliente do hotspot.
type Portal = portal.Portal

// PortalOverview junta o estado, o historico e as mensagens de um dispositivo.
type PortalOverview = portal.Overview

// NewPortal cria o portal usado por internal/mobileportal.
func NewPortal(db *sql.DB, worker *workerapi.Client, audit *audit.Client) *Portal {
	return portal.New(db, worker, audit)
}
