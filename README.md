<p align="center">
  <picture>
    <source media="(prefers-color-scheme: dark)" srcset="docs/brand/nervum-logo-dark.svg">
    <source media="(prefers-color-scheme: light)" srcset="docs/brand/nervum-logo-light.svg">
    <img alt="Nervum" src="docs/brand/nervum-logo-light.svg" width="280">
  </picture>
</p>

<p align="center">
  <strong>Mapeie, documente e acompanhe a saúde da sua infraestrutura de engenharia — num app desktop local-first.</strong>
</p>

<p align="center">
  <a href="#"><img alt="Go" src="https://img.shields.io/badge/Go-1.25-00ADD8?logo=go&logoColor=white"></a>
  <a href="#"><img alt="Wails" src="https://img.shields.io/badge/Wails-v2-DF0000?logo=wails&logoColor=white"></a>
  <a href="#"><img alt="React" src="https://img.shields.io/badge/React-19-61DAFB?logo=react&logoColor=white"></a>
  <a href="#"><img alt="TypeScript" src="https://img.shields.io/badge/TypeScript-5-3178C6?logo=typescript&logoColor=white"></a>
  <a href="#"><img alt="SQLite" src="https://img.shields.io/badge/SQLite-local--first-003B57?logo=sqlite&logoColor=white"></a>
  <a href="#"><img alt="Status" src="https://img.shields.io/badge/status-em%20desenvolvimento-yellow"></a>
</p>

---

**Nervum Desktop** é a versão desktop do Nervum: uma ferramenta para times de
engenharia mapearem seus sistemas (serviços, bancos, filas) e as relações
entre eles, com documentação, fluxogramas de processo, diagramas de banco e
um financeiro operacional simples — tudo num único binário, sem depender de
um backend remoto.

É a evolução nativa de [`nervum-django`](../nervum-django) (API) +
[`nervum-ui`](../nervum-ui) (SPA React), reconstruída como um app **Wails
(Go) + React**, local-first: cada instalação guarda seus próprios dados em
SQLite, sem servidor para manter no ar.

## Índice

- [Features](#features)
- [Stack](#stack)
- [Como rodar](#como-rodar)
- [Estrutura do projeto](#estrutura-do-projeto)
- [Roadmap](#roadmap)
- [Contribuindo](#contribuindo)
- [Licença](#licença)

## Features

| Módulo | O que faz | Status |
|---|---|---|
| 🔐 Auth | Registro, login e sessão local (bcrypt) | ✅ |
| 🏢 Organizations | Dados do workspace local | ✅ |
| 🌐 Environments | Ambientes (prod/staging/dev) por organização | ✅ |
| 🗺️ Entities & Relationships | Mapa de sistemas + health check periódico | ✅ (backend) / 🚧 (canvas) |
| 💸 Payables | Contas a pagar recorrentes, com geração automática de lançamentos | ✅ |
| 👥 Teams | Times e papéis granulares de acesso | 🧩 estrutura pronta |
| 📄 Docs | Wiki interna em Markdown | 🧩 estrutura pronta |
| 🔀 Flows | Fluxogramas de processo | 🧩 estrutura pronta |
| 🧬 Schemas | Diagramas ER + import de DDL | 🧩 estrutura pronta |
| 🔌 Integrations | GitHub, Google Cloud, Sentry, Jira | 🧩 estrutura pronta |
| 💳 Billing | Planos e assinatura (Stripe) | 🧩 estrutura pronta |

> ✅ funcional · 🚧 em progresso · 🧩 schema e pacote Go criados, lógica a implementar

Veja o [ROADMAP.md](ROADMAP.md) para o plano completo, fase a fase.

## Stack

**Backend**
- [Go](https://go.dev/) 1.25+
- [Wails v2](https://wails.io/) — empacota o Go + a webview nativa do SO num único binário
- SQLite ([`modernc.org/sqlite`](https://pkg.go.dev/modernc.org/sqlite), driver puro em Go, sem cgo) via [`sqlx`](https://github.com/jmoiron/sqlx)

**Frontend**
- React 19 + TypeScript, Vite
- Tailwind CSS 4
- Radix UI (componentes estilo shadcn)
- React Router 7 (`HashRouter`)
- `@xyflow/react` (mapa de sistemas), Recharts (gráficos), React Hook Form + Zod

## Como rodar

Pré-requisitos: [Go](https://go.dev/dl/) 1.25+, [Node.js](https://nodejs.org/) 20+ e o [Wails CLI](https://wails.io/docs/gettingstarted/installation):

```bash
go install github.com/wailsapp/wails/v2/cmd/wails@latest
```

Clone e rode em modo de desenvolvimento (hot-reload do frontend + backend Go):

```bash
git clone <este-repositório>
cd nervum-desktop
make dev
```

Para gerar o binário/`.app` distribuível:

```bash
make build
# saída em build/bin/
```

Outros comandos úteis estão no [`Makefile`](Makefile) (`make test`, `make generate`, `make clean`).

## Estrutura do projeto

```text
nervum-desktop/
├── app.go                  # App struct do Wails, bootstrap e ciclo de vida
├── main.go                 # Entry point, janela e bind dos services
├── internal/
│   ├── db/                 # Conexão SQLite + migrations embarcadas
│   ├── models/              # Structs de domínio compartilhadas
│   ├── auth/                 # Registro, login, sessão
│   ├── organizations/         # Workspace local
│   ├── environments/           # Ambientes
│   ├── entities/                # Mapa de sistemas + health check
│   ├── payables/                  # Contas a pagar
│   └── teams|docs|flows|schemas|integrations|billing|internaladmin/
│       # módulos com schema e pacote Go prontos, lógica a implementar
└── frontend/
    └── src/
        ├── app/layouts/      # AppLayout, DashboardLayout, ProtectedRoute
        ├── app/pages/        # Uma página por rota (ver ROADMAP.md)
        ├── components/ui/    # Botão, card, input, label, badge (Radix + cva)
        └── context/          # AuthContext ligado aos bindings do Wails
```

## Roadmap

O plano de migração completo — decisões de arquitetura, paridade de páginas
com o `nervum-ui` e as fases de implementação — está em
**[ROADMAP.md](ROADMAP.md)**.

## Contribuindo

Projeto em estágio inicial de migração. Issues e PRs são bem-vindos,
especialmente nos módulos ainda marcados como 🧩 no roadmap.

## Licença

A definir.
