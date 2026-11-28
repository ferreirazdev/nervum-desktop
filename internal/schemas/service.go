// Package schemas implementará diagramas ER (DatabaseSchema/SchemaTable/
// SchemaColumn/SchemaForeignKey), espelhando apps/schemas do Django —
// incluindo SaveGraph (PUT /schemas/{id}/graph) e ImportDDL (parser de DDL
// SQL em schemas/ddl.go, porta de apps/schemas/ddl.py). Fase 2 do roadmap.
package schemas

import "github.com/jmoiron/sqlx"

type Service struct {
	db *sqlx.DB
}

func NewService(db *sqlx.DB) *Service {
	return &Service{db: db}
}

// TODO: List, Get, Create, Update, Delete, SaveGraph, ImportDDL.
