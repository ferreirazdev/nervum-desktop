package main

import (
	"context"
	"log"
	"time"

	"github.com/wailsapp/wails/v2/pkg/runtime"

	"nervum-desktop/internal/auth"
	appdb "nervum-desktop/internal/db"
	"nervum-desktop/internal/entities"
	"nervum-desktop/internal/environments"
	"nervum-desktop/internal/organizations"
	"nervum-desktop/internal/payables"
)

const healthCheckInterval = 2 * time.Minute

// App é o struct raiz do Wails: guarda o contexto de runtime e expõe métodos
// de ciclo de vida/bootstrap. A lógica de negócio de cada módulo vive em
// internal/<modulo>/service.go e é vinculada ao frontend separadamente
// (ver Bind em main.go), para manter cada API pequena e espelhar os apps
// Django um a um.
type App struct {
	ctx context.Context

	Auth          *auth.Service
	Organizations *organizations.Service
	Environments  *environments.Service
	Entities      *entities.Service
	Payables      *payables.Service
}

// NewApp cria o App e já abre o banco local (SQLite em ~/Library/Application
// Support/nervum-desktop no macOS), aplicando migrations.
func NewApp() *App {
	dataDir, err := dataDirectory()
	if err != nil {
		log.Fatalf("resolving data directory: %v", err)
	}

	database, err := appdb.Open(dataDir)
	if err != nil {
		log.Fatalf("opening database: %v", err)
	}

	return &App{
		Auth:          auth.NewService(database),
		Organizations: organizations.NewService(database),
		Environments:  environments.NewService(database),
		Entities:      entities.NewService(database),
		Payables:      payables.NewService(database),
	}
}

// startup é chamado pelo runtime do Wails quando a janela é criada.
func (a *App) startup(ctx context.Context) {
	a.ctx = ctx
	go a.runHealthCheckLoop()
}

// runHealthCheckLoop substitui o management command `healthcheck` do Django
// (antes disparado por cron externo) por um ticker interno ao processo.
func (a *App) runHealthCheckLoop() {
	ticker := time.NewTicker(healthCheckInterval)
	defer ticker.Stop()

	for range ticker.C {
		if err := a.Entities.HealthCheckAll(); err != nil {
			log.Printf("health check loop error: %v", err)
			continue
		}
		if a.ctx != nil {
			runtime.EventsEmit(a.ctx, "entities:health-checked")
		}
	}
}
