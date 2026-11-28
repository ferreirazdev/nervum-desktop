// Package auth implementa registro/login/sessão local, substituindo o cookie
// de sessão opaco do Django (accounts/core.auth.SessionAuth) por uma sessão
// mantida em memória no processo do app desktop (um usuário logado por vez).
package auth

import (
	"errors"
	"time"

	"github.com/google/uuid"
	"github.com/jmoiron/sqlx"
	"golang.org/x/crypto/bcrypt"

	"nervum-desktop/internal/models"
)

var (
	ErrInvalidCredentials = errors.New("email ou senha inválidos")
	ErrEmailTaken         = errors.New("já existe uma conta com este e-mail")
	ErrNotAuthenticated   = errors.New("nenhuma sessão ativa")
)

const sessionTTL = 30 * 24 * time.Hour

type Service struct {
	db *sqlx.DB

	// currentSessionID é a sessão ativa do processo. O app desktop roda
	// como um único usuário local por vez; múltiplas janelas/perfis ficariam
	// em bancos de dados separados por data dir.
	currentSessionID string
}

func NewService(db *sqlx.DB) *Service {
	return &Service{db: db}
}

type RegisterInput struct {
	OrganizationName string `json:"organizationName"`
	Email            string `json:"email"`
	Password         string `json:"password"`
	FullName         string `json:"fullName"`
}

// Register cria a organização local e o primeiro usuário (role=admin).
func (s *Service) Register(in RegisterInput) (*models.User, error) {
	var existing int
	if err := s.db.Get(&existing, `SELECT COUNT(*) FROM users WHERE email = ?`, in.Email); err != nil {
		return nil, err
	}
	if existing > 0 {
		return nil, ErrEmailTaken
	}

	hash, err := bcrypt.GenerateFromPassword([]byte(in.Password), bcrypt.DefaultCost)
	if err != nil {
		return nil, err
	}

	now := time.Now().UTC().Format(time.RFC3339)
	orgID := uuid.NewString()
	userID := uuid.NewString()

	tx, err := s.db.Beginx()
	if err != nil {
		return nil, err
	}
	defer tx.Rollback()

	if _, err := tx.Exec(
		`INSERT INTO organizations (id, name, subscription_status, created_at, updated_at)
		 VALUES (?, ?, 'trialing', ?, ?)`,
		orgID, in.OrganizationName, now, now,
	); err != nil {
		return nil, err
	}

	if _, err := tx.Exec(
		`INSERT INTO users (id, organization_id, email, password_hash, full_name, timezone, locale, role, dashboard_defaults_json, created_at, updated_at)
		 VALUES (?, ?, ?, ?, ?, 'UTC', 'pt-BR', 'admin', '{}', ?, ?)`,
		userID, orgID, in.Email, string(hash), in.FullName, now, now,
	); err != nil {
		return nil, err
	}

	if _, err := tx.Exec(`UPDATE organizations SET owner_id = ? WHERE id = ?`, userID, orgID); err != nil {
		return nil, err
	}

	if err := tx.Commit(); err != nil {
		return nil, err
	}

	return s.userByID(userID)
}

type LoginInput struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}

// Login valida a senha e abre uma sessão local, análoga à criação de Session
// no backend Django (accounts.models.Session).
func (s *Service) Login(in LoginInput) (*models.User, error) {
	var user models.User
	err := s.db.Get(&user, `SELECT * FROM users WHERE email = ? AND deleted_at IS NULL`, in.Email)
	if err != nil {
		return nil, ErrInvalidCredentials
	}

	if bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte(in.Password)) != nil {
		return nil, ErrInvalidCredentials
	}

	sessionID := uuid.NewString()
	now := time.Now().UTC()
	if _, err := s.db.Exec(
		`INSERT INTO sessions (id, user_id, expires_at, created_at) VALUES (?, ?, ?, ?)`,
		sessionID, user.ID, now.Add(sessionTTL).Format(time.RFC3339), now.Format(time.RFC3339),
	); err != nil {
		return nil, err
	}

	s.currentSessionID = sessionID
	return &user, nil
}

// Logout encerra (soft-delete) a sessão ativa.
func (s *Service) Logout() error {
	if s.currentSessionID == "" {
		return nil
	}
	now := time.Now().UTC().Format(time.RFC3339)
	_, err := s.db.Exec(`UPDATE sessions SET deleted_at = ? WHERE id = ?`, now, s.currentSessionID)
	s.currentSessionID = ""
	return err
}

// Me retorna o usuário da sessão ativa, ou ErrNotAuthenticated.
func (s *Service) Me() (*models.User, error) {
	if s.currentSessionID == "" {
		return nil, ErrNotAuthenticated
	}

	var userID string
	err := s.db.Get(&userID,
		`SELECT user_id FROM sessions WHERE id = ? AND deleted_at IS NULL AND expires_at > ?`,
		s.currentSessionID, time.Now().UTC().Format(time.RFC3339),
	)
	if err != nil {
		s.currentSessionID = ""
		return nil, ErrNotAuthenticated
	}

	return s.userByID(userID)
}

func (s *Service) userByID(id string) (*models.User, error) {
	var user models.User
	if err := s.db.Get(&user, `SELECT * FROM users WHERE id = ?`, id); err != nil {
		return nil, err
	}
	return &user, nil
}
