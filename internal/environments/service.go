// Package environments implementa CRUD de ambientes (dev/staging/prod etc.)
// dentro de uma organização, espelhando o app "environments" do Django.
package environments

import (
	"time"

	"github.com/google/uuid"
	"github.com/jmoiron/sqlx"

	"nervum-desktop/internal/models"
)

type Service struct {
	db *sqlx.DB
}

func NewService(db *sqlx.DB) *Service {
	return &Service{db: db}
}

func (s *Service) List(organizationID string) ([]models.Environment, error) {
	envs := []models.Environment{}
	err := s.db.Select(&envs, `SELECT * FROM environments WHERE organization_id = ? ORDER BY name`, organizationID)
	return envs, err
}

func (s *Service) Get(id string) (*models.Environment, error) {
	var env models.Environment
	if err := s.db.Get(&env, `SELECT * FROM environments WHERE id = ?`, id); err != nil {
		return nil, err
	}
	return &env, nil
}

type CreateInput struct {
	OrganizationID string  `json:"organizationId"`
	Name           string  `json:"name"`
	Description    *string `json:"description"`
}

func (s *Service) Create(in CreateInput) (*models.Environment, error) {
	id := uuid.NewString()
	now := time.Now().UTC().Format(time.RFC3339)
	_, err := s.db.Exec(
		`INSERT INTO environments (id, organization_id, name, description, status, created_at, updated_at)
		 VALUES (?, ?, ?, ?, 'active', ?, ?)`,
		id, in.OrganizationID, in.Name, in.Description, now, now,
	)
	if err != nil {
		return nil, err
	}
	return s.Get(id)
}

type UpdateInput struct {
	Name        string  `json:"name"`
	Description *string `json:"description"`
	Status      string  `json:"status"`
}

func (s *Service) Update(id string, in UpdateInput) (*models.Environment, error) {
	now := time.Now().UTC().Format(time.RFC3339)
	_, err := s.db.Exec(
		`UPDATE environments SET name = ?, description = ?, status = ?, updated_at = ? WHERE id = ?`,
		in.Name, in.Description, in.Status, now, id,
	)
	if err != nil {
		return nil, err
	}
	return s.Get(id)
}

func (s *Service) Delete(id string) error {
	_, err := s.db.Exec(`DELETE FROM environments WHERE id = ?`, id)
	return err
}
