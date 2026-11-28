// Package organizations gerencia o tenant local (dados da empresa/workspace).
package organizations

import (
	"time"

	"github.com/jmoiron/sqlx"

	"nervum-desktop/internal/models"
)

type Service struct {
	db *sqlx.DB
}

func NewService(db *sqlx.DB) *Service {
	return &Service{db: db}
}

func (s *Service) Get(id string) (*models.Organization, error) {
	var org models.Organization
	if err := s.db.Get(&org, `SELECT * FROM organizations WHERE id = ?`, id); err != nil {
		return nil, err
	}
	return &org, nil
}

type UpdateInput struct {
	Name    string  `json:"name"`
	Website *string `json:"website"`
}

func (s *Service) Update(id string, in UpdateInput) (*models.Organization, error) {
	now := time.Now().UTC().Format(time.RFC3339)
	if _, err := s.db.Exec(
		`UPDATE organizations SET name = ?, website = ?, updated_at = ? WHERE id = ?`,
		in.Name, in.Website, now, id,
	); err != nil {
		return nil, err
	}
	return s.Get(id)
}
