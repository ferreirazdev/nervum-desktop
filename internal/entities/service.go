// Package entities implementa o CRUD dos nós do mapa de sistemas (serviços,
// bancos, filas) e das relações entre eles, espelhando apps/entities e
// apps/relationships do Django. O health check periódico (que no Django roda
// via management command + cron externo) deve ser implementado aqui como uma
// goroutine com time.Ticker, disparada a partir de app.go (ver TODO em HealthCheckAll).
package entities

import (
	"net/http"
	"time"

	"github.com/google/uuid"
	"github.com/jmoiron/sqlx"

	"nervum-desktop/internal/models"
)

type Service struct {
	db         *sqlx.DB
	httpClient *http.Client
}

func NewService(db *sqlx.DB) *Service {
	return &Service{db: db, httpClient: &http.Client{Timeout: 10 * time.Second}}
}

func (s *Service) List(environmentID string) ([]models.Entity, error) {
	out := []models.Entity{}
	err := s.db.Select(&out, `SELECT * FROM entities WHERE environment_id = ? ORDER BY name`, environmentID)
	return out, err
}

func (s *Service) Get(id string) (*models.Entity, error) {
	var e models.Entity
	if err := s.db.Get(&e, `SELECT * FROM entities WHERE id = ?`, id); err != nil {
		return nil, err
	}
	return &e, nil
}

type UpsertInput struct {
	EnvironmentID  string  `json:"environmentId"`
	Type           string  `json:"type"`
	Name           string  `json:"name"`
	OwnerTeam      *string `json:"ownerTeam"`
	MetadataJSON   string  `json:"metadataJson"`
	HealthCheckURL *string `json:"healthCheckUrl"`
}

func (s *Service) Create(in UpsertInput) (*models.Entity, error) {
	id := uuid.NewString()
	now := time.Now().UTC().Format(time.RFC3339)
	metadata := in.MetadataJSON
	if metadata == "" {
		metadata = "{}"
	}
	_, err := s.db.Exec(
		`INSERT INTO entities (id, environment_id, type, name, status, owner_team, metadata_json, health_check_url, health_check_headers_json, created_at, updated_at)
		 VALUES (?, ?, ?, ?, 'unknown', ?, ?, ?, '{}', ?, ?)`,
		id, in.EnvironmentID, in.Type, in.Name, in.OwnerTeam, metadata, in.HealthCheckURL, now, now,
	)
	if err != nil {
		return nil, err
	}
	return s.Get(id)
}

func (s *Service) Update(id string, in UpsertInput) (*models.Entity, error) {
	now := time.Now().UTC().Format(time.RFC3339)
	_, err := s.db.Exec(
		`UPDATE entities SET type = ?, name = ?, owner_team = ?, metadata_json = ?, health_check_url = ?, updated_at = ? WHERE id = ?`,
		in.Type, in.Name, in.OwnerTeam, in.MetadataJSON, in.HealthCheckURL, now, id,
	)
	if err != nil {
		return nil, err
	}
	return s.Get(id)
}

func (s *Service) Delete(id string) error {
	if _, err := s.db.Exec(`DELETE FROM relationships WHERE from_entity_id = ? OR to_entity_id = ?`, id, id); err != nil {
		return err
	}
	_, err := s.db.Exec(`DELETE FROM entities WHERE id = ?`, id)
	return err
}

// ListRelationships retorna as arestas do grafo para um ambiente.
func (s *Service) ListRelationships(environmentID string) ([]models.Relationship, error) {
	out := []models.Relationship{}
	err := s.db.Select(&out, `SELECT * FROM relationships WHERE environment_id = ?`, environmentID)
	return out, err
}

type CreateRelationshipInput struct {
	EnvironmentID string `json:"environmentId"`
	FromEntityID  string `json:"fromEntityId"`
	ToEntityID    string `json:"toEntityId"`
	Type          string `json:"type"`
}

func (s *Service) CreateRelationship(in CreateRelationshipInput) (*models.Relationship, error) {
	id := uuid.NewString()
	now := time.Now().UTC().Format(time.RFC3339)
	_, err := s.db.Exec(
		`INSERT INTO relationships (id, environment_id, from_entity_id, to_entity_id, type, metadata_json, created_at)
		 VALUES (?, ?, ?, ?, ?, '{}', ?)`,
		id, in.EnvironmentID, in.FromEntityID, in.ToEntityID, in.Type, now,
	)
	if err != nil {
		return nil, err
	}
	var rel models.Relationship
	if err := s.db.Get(&rel, `SELECT * FROM relationships WHERE id = ?`, id); err != nil {
		return nil, err
	}
	return &rel, nil
}

func (s *Service) DeleteRelationship(id string) error {
	_, err := s.db.Exec(`DELETE FROM relationships WHERE id = ?`, id)
	return err
}

// HealthCheckAll faz probe HTTP de todas as entidades com health_check_url
// configurado, atualizando status (healthy/critical). Equivalente ao
// management command `healthcheck` do Django, porém disparado por um
// time.Ticker no próprio app (ver app.go) em vez de cron externo.
func (s *Service) HealthCheckAll() error {
	entities := []models.Entity{}
	if err := s.db.Select(&entities, `SELECT * FROM entities WHERE health_check_url IS NOT NULL AND health_check_url != ''`); err != nil {
		return err
	}

	now := time.Now().UTC().Format(time.RFC3339)
	for _, e := range entities {
		method := "GET"
		if e.HealthCheckMethod != nil && *e.HealthCheckMethod != "" {
			method = *e.HealthCheckMethod
		}

		status := "critical"
		req, err := http.NewRequest(method, *e.HealthCheckURL, nil)
		if err == nil {
			resp, err := s.httpClient.Do(req)
			if err == nil {
				expected := 200
				if e.HealthCheckExpectedStatus != nil {
					expected = *e.HealthCheckExpectedStatus
				}
				if resp.StatusCode == expected {
					status = "healthy"
				}
				resp.Body.Close()
			}
		}

		if _, err := s.db.Exec(
			`UPDATE entities SET status = ?, last_health_check_at = ?, updated_at = ? WHERE id = ?`,
			status, now, now, e.ID,
		); err != nil {
			return err
		}
	}

	return nil
}
