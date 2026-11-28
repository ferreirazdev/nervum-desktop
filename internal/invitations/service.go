// Package invitations implementará convites por e-mail para novos membros.
// No Django o fluxo de aceite é público (sem auth) via token; no desktop app
// isso provavelmente vira um fluxo de "exportar/importar convite" ou um link
// que abre o app via deep link custom-protocol (nervum://invite/<token>).
// Fase 2 do roadmap — decisão de UX pendente.
package invitations

import "github.com/jmoiron/sqlx"

type Service struct {
	db *sqlx.DB
}

func NewService(db *sqlx.DB) *Service {
	return &Service{db: db}
}

// TODO: Create, List, Revoke, GetByToken, Accept.
