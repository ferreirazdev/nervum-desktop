// Package teams implementará CRUD de times, papéis granulares (TeamRole) e
// associação usuário-time, espelhando apps/teams do Django (teams/access.go
// concentra hoje a lógica de permissão por recurso: environments/map/schemas/
// flows/docs/repos). Fase 2 do roadmap.
//
// Tabelas já disponíveis: teams, team_environments, team_roles, user_teams
// (ver internal/db/migrations/0001_init.sql e internal/models/models.go).
package teams

import "github.com/jmoiron/sqlx"

type Service struct {
	db *sqlx.DB
}

func NewService(db *sqlx.DB) *Service {
	return &Service{db: db}
}

// TODO: List, Get, Create, Update, Delete, UpdateMembers, UpdateRoles.
