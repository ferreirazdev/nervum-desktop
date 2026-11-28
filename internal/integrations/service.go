// Package integrations implementará conexão OAuth/token com GitHub, Google
// Cloud, Sentry e Jira, e os endpoints "dashboard" somente-leitura que hoje
// vivem em nervum-django/apps/integrations/dashboard.go (~34KB, maior módulo
// do backend). Tokens devem ser criptografados em repouso — ver crypto.go
// (a criar, AES-GCM com chave derivada de uma master key guardada no
// keychain do SO via runtime do Wails, em vez de variável de ambiente fixa
// como no Django).
//
// Fluxo OAuth num app desktop: abrir o browser do sistema para a tela de
// autorização e capturar o callback via servidor HTTP local efêmero
// (localhost:PORT) ou custom URL scheme (nervum://oauth/callback), nunca
// via webview embutida (requisito de segurança dos provedores OAuth).
// Fase 3 do roadmap.
package integrations

import "github.com/jmoiron/sqlx"

type Service struct {
	db *sqlx.DB
}

func NewService(db *sqlx.DB) *Service {
	return &Service{db: db}
}

// TODO: Connect(provider), Disconnect, List, GitHubOverview, GCloudBuilds,
// GCloudServicesHealth, SentryIssues, JiraIssues.
