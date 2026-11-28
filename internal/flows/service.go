// Package flows implementará fluxogramas de processo (Flow/FlowNode/FlowEdge),
// espelhando apps/flows do Django, incluindo o endpoint de salvar o grafo
// inteiro de uma vez (SaveGraph, equivalente a PUT /flows/{id}/graph).
// Fase 2 do roadmap — depende da escolha de lib de canvas no frontend
// (@xyflow/react, já usada no mapa de sistemas, serve também aqui).
package flows

import "github.com/jmoiron/sqlx"

type Service struct {
	db *sqlx.DB
}

func NewService(db *sqlx.DB) *Service {
	return &Service{db: db}
}

// TODO: List, Get, Create, Update, Delete, SaveGraph.
