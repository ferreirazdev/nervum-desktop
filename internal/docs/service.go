// Package docs implementará a wiki interna (DocPage/DocLink), espelhando
// apps/docs do Django. Conteúdo é Markdown (ContentMD); edição rica e
// menções a entidades ficam a cargo do frontend. Fase 2 do roadmap.
package docs

import "github.com/jmoiron/sqlx"

type Service struct {
	db *sqlx.DB
}

func NewService(db *sqlx.DB) *Service {
	return &Service{db: db}
}

// TODO: List, Get, Create, Update, Delete, ListByEntity.
