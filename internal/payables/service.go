// Package payables implementa o "contas a pagar" interno, portado de
// nervum-django/apps/payables (schedule.py + service.py). Regra central:
// cada PayableAccount recorrente materializa um PayableEntry por período
// (YYYY-MM), com UNIQUE(account_id, period) garantindo idempotência — rodar
// EnsureEntriesForWindow mais de uma vez não duplica lançamentos.
package payables

import (
	"fmt"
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

func (s *Service) ListAccounts(organizationID string) ([]models.PayableAccount, error) {
	out := []models.PayableAccount{}
	err := s.db.Select(&out, `SELECT * FROM payable_accounts WHERE organization_id = ? ORDER BY name`, organizationID)
	return out, err
}

type CreateAccountInput struct {
	OrganizationID string  `json:"organizationId"`
	Name           string  `json:"name"`
	Recurrence     string  `json:"recurrence"` // once | monthly | yearly
	DueDay         *int    `json:"dueDay"`
	DueMonth       *int    `json:"dueMonth"`
	DueDate        *string `json:"dueDate"`
	AmountMode     string  `json:"amountMode"` // fixed | on_entry
	AmountCents    int     `json:"amountCents"`
	Currency       string  `json:"currency"`
	Category       *string `json:"category"`
}

func (s *Service) CreateAccount(in CreateAccountInput) (*models.PayableAccount, error) {
	id := uuid.NewString()
	now := time.Now().UTC().Format(time.RFC3339)
	_, err := s.db.Exec(
		`INSERT INTO payable_accounts (id, organization_id, name, recurrence, due_day, due_month, due_date, amount_mode, amount_cents, currency, category, created_at, updated_at)
		 VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		id, in.OrganizationID, in.Name, in.Recurrence, in.DueDay, in.DueMonth, in.DueDate, in.AmountMode, in.AmountCents, in.Currency, in.Category, now, now,
	)
	if err != nil {
		return nil, err
	}
	var acc models.PayableAccount
	if err := s.db.Get(&acc, `SELECT * FROM payable_accounts WHERE id = ?`, id); err != nil {
		return nil, err
	}
	return &acc, nil
}

// dueDateForPeriod calcula a data de vencimento de uma conta recorrente para
// um período (primeiro dia do mês), clampando due_day em meses mais curtos
// (ex.: due_day=31 em fevereiro vira o último dia do mês), igual ao
// comportamento de nervum-django/apps/payables/schedule.py.
func dueDateForPeriod(acc models.PayableAccount, period time.Time) (time.Time, error) {
	switch acc.Recurrence {
	case "monthly":
		day := 1
		if acc.DueDay != nil {
			day = *acc.DueDay
		}
		lastDay := time.Date(period.Year(), period.Month()+1, 0, 0, 0, 0, 0, time.UTC).Day()
		if day > lastDay {
			day = lastDay
		}
		return time.Date(period.Year(), period.Month(), day, 0, 0, 0, 0, time.UTC), nil

	case "yearly":
		if acc.DueMonth == nil || acc.DueDay == nil {
			return time.Time{}, fmt.Errorf("conta anual sem due_month/due_day")
		}
		if int(period.Month()) != *acc.DueMonth {
			return time.Time{}, fmt.Errorf("período fora do mês de recorrência anual")
		}
		lastDay := time.Date(period.Year(), time.Month(*acc.DueMonth+1), 0, 0, 0, 0, 0, time.UTC).Day()
		day := *acc.DueDay
		if day > lastDay {
			day = lastDay
		}
		return time.Date(period.Year(), time.Month(*acc.DueMonth), day, 0, 0, 0, 0, time.UTC), nil

	case "once":
		if acc.DueDate == nil {
			return time.Time{}, fmt.Errorf("conta avulsa sem due_date")
		}
		return time.Parse("2006-01-02", *acc.DueDate)

	default:
		return time.Time{}, fmt.Errorf("recorrência desconhecida: %s", acc.Recurrence)
	}
}

// EnsureEntriesForWindow materializa os PayableEntry do mês atual e do mês
// anterior para todas as contas da organização (mesma janela usada pelo
// backend Django). Idempotente: INSERT OR IGNORE respeita o UNIQUE(account_id, period).
func (s *Service) EnsureEntriesForWindow(organizationID string) error {
	accounts, err := s.ListAccounts(organizationID)
	if err != nil {
		return err
	}

	now := time.Now().UTC()
	currentPeriod := time.Date(now.Year(), now.Month(), 1, 0, 0, 0, 0, time.UTC)
	previousPeriod := currentPeriod.AddDate(0, -1, 0)

	for _, acc := range accounts {
		for _, period := range []time.Time{previousPeriod, currentPeriod} {
			dueDate, err := dueDateForPeriod(acc, period)
			if err != nil {
				continue // período não aplicável a esta conta (ex.: anual fora do mês)
			}

			periodKey := period.Format("2006-01")
			nowStr := time.Now().UTC().Format(time.RFC3339)
			_, err = s.db.Exec(
				`INSERT OR IGNORE INTO payable_entries (id, account_id, period, amount_cents, due_date, status, created_at, updated_at)
				 VALUES (?, ?, ?, ?, ?, 'open', ?, ?)`,
				uuid.NewString(), acc.ID, periodKey, acc.AmountCents, dueDate.Format("2006-01-02"), nowStr, nowStr,
			)
			if err != nil {
				return err
			}
		}
	}

	return nil
}

// ListEntries materializa a janela atual e retorna o ledger ordenado por
// vencimento, com o nome/categoria da conta já resolvidos (join).
func (s *Service) ListEntries(organizationID string) ([]EntryWithAccount, error) {
	if err := s.EnsureEntriesForWindow(organizationID); err != nil {
		return nil, err
	}

	out := []EntryWithAccount{}
	err := s.db.Select(&out, `
		SELECT e.*, a.name AS account_name, a.category AS account_category, a.currency AS account_currency
		FROM payable_entries e
		JOIN payable_accounts a ON a.id = e.account_id
		WHERE a.organization_id = ?
		ORDER BY e.due_date
	`, organizationID)
	return out, err
}

type EntryWithAccount struct {
	models.PayableEntry
	AccountName     string  `db:"account_name" json:"accountName"`
	AccountCategory *string `db:"account_category" json:"accountCategory,omitempty"`
	AccountCurrency string  `db:"account_currency" json:"accountCurrency"`
}

func (s *Service) Pay(entryID string) error {
	now := time.Now().UTC().Format(time.RFC3339)
	_, err := s.db.Exec(`UPDATE payable_entries SET status = 'paid', paid_at = ?, updated_at = ? WHERE id = ?`, now, now, entryID)
	return err
}

func (s *Service) Reopen(entryID string) error {
	now := time.Now().UTC().Format(time.RFC3339)
	_, err := s.db.Exec(`UPDATE payable_entries SET status = 'open', paid_at = NULL, updated_at = ? WHERE id = ?`, now, entryID)
	return err
}
