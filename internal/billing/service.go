// Package billing implementará planos e assinatura via Stripe. No desktop app
// o checkout/portal do Stripe continuam sendo abertos no navegador externo do
// sistema (runtime.BrowserOpenURL do Wails), já que são páginas hospedadas.
// O webhook do Stripe deixa de fazer sentido sem servidor público fixo:
// Fase 3 precisa decidir entre (a) polling periódico da API Stripe para
// sincronizar status de assinatura, ou (b) um pequeno relay serverless que
// encaminha eventos de webhook para o app via long-poll/push.
// entitlements.go deve portar os limites por plano (max_users, max_environments
// etc.) do módulo equivalente em nervum-django/apps/billing/entitlements.py.
package billing

import "github.com/jmoiron/sqlx"

type Service struct {
	db *sqlx.DB
}

func NewService(db *sqlx.DB) *Service {
	return &Service{db: db}
}

// TODO: ListPlans, CurrentSubscription, OpenCheckout, OpenPortal, Invoices.
