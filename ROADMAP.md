# Roadmap — Nervum Desktop (Wails + Go)

Migração do SaaS web **nervum-django** (Django Ninja + Postgres) e **nervum-ui**
(React + Vite) para um aplicativo desktop único em **Wails v2 (Go) + React**.

## Decisão de arquitetura

O app desktop é **local-first**: não roda um servidor Django por trás. O
backend Go reimplementa a lógica de negócio e persiste em **SQLite local**
(um arquivo `nervum.db` por instalação, em
`~/Library/Application Support/nervum-desktop` no macOS). O frontend React
roda embutido na janela do Wails e chama o Go diretamente via bindings
gerados (`wailsjs/go/...`), sem REST/HTTP interno — não há mais "API" no
sentido cliente-servidor, apenas chamadas de função tipadas.

Isso significa:
- **Sem Celery/cron externo** → vira goroutine com `time.Ticker` dentro do
  próprio processo (já implementado para o health check de entidades).
- **Sem cookie de sessão HTTP** → sessão é um objeto em memória no processo
  do app (um usuário logado por vez, por instalação).
- **Stripe, GitHub, GCloud, Sentry, Jira** continuam sendo chamadas HTTP
  normais a partir do Go, mas fluxos OAuth e checkout precisam abrir o
  navegador do sistema (`runtime.BrowserOpenURL`) em vez de redirects web.
- **`internaladmin`** (painel operador cross-tenant) não tem equivalente
  natural sem um backend central — ver nota no módulo, decisão de produto
  pendente (Fase 4).

Esta é a leitura mais direta do pedido ("transformar django + ui em um app
wails"), mas é uma decisão reversível nesta fase inicial — se a ideia for
manter um backend remoto compartilhado (multi-dispositivo, multi-usuário
real-time) e o Wails ser só uma casca sobre a API existente, o scaffold
muda bastante. Sinalizar se for esse o caso.

## O que já existe neste projeto base

- `internal/db` — abre SQLite e aplica migrations embarcadas (`embed.FS`).
- `internal/models` — structs Go de todas as entidades (porta 1:1 dos models
  Django).
- `internal/auth` — registro, login, logout, sessão em memória (bcrypt).
- `internal/organizations`, `internal/environments`, `internal/entities` —
  CRUD completo + grafo de relações + health check periódico.
- `internal/payables` — lógica de recorrência/vencimento portada do backend
  Django (`schedule.py`), com materialização idempotente de lançamentos.
- `internal/teams`, `internal/invitations`, `internal/billing`,
  `internal/integrations`, `internal/flows`, `internal/schemas`,
  `internal/docs`, `internal/internaladmin` — pacotes criados com os
  comentários de porta e TODOs, prontos para receber a implementação.
- Frontend: Tailwind v4, Radix + componentes estilo shadcn (`button`, `card`,
  `input`, `label`, `badge`), React Router (`HashRouter`), layout de
  dashboard com sidebar, `AuthContext` plugado no backend real, páginas de
  Login/Registro/Ambientes/Contas a pagar já funcionais ponta a ponta, demais
  páginas como placeholders navegáveis.
- Build verificado: `wails build` gera `.app` funcional, cria o banco SQLite
  e roda sem crash.

## Páginas / rotas (paridade com nervum-ui)

| Rota | Página | Status neste scaffold | Fase |
|---|---|---|---|
| `/login`, `/register` | Autenticação | **Funcional** (contra `internal/auth`) | 1 |
| `/dashboard` | Hub principal | Placeholder com texto | 1→3 |
| `/environments` | Lista de ambientes | **Funcional** (CRUD real) | 1 |
| `/environments/:envId` | Mapa de sistemas (canvas) | Placeholder — precisa `@xyflow/react` + `internal/entities` | 1 |
| `/flows`, `/flows/:id` | Fluxogramas de processo | Placeholder — `internal/flows` é stub | 2 |
| `/schemas`, `/schemas/:id` | Diagramas ER + import DDL | Placeholder — `internal/schemas` é stub | 2 |
| `/docs`, `/docs/:id` | Wiki interna (Markdown) | Placeholder — `internal/docs` é stub | 2 |
| `/organization` | Dados da organização | Placeholder (service já pronto, falta UI) | 1 |
| `/teams` | Times e papéis granulares | Placeholder — `internal/teams` é stub | 2 |
| `/users` | Usuários da organização | Placeholder | 2 |
| `/profile` | Perfil do usuário logado | Placeholder | 1 |
| `/integrations`, `/integrations/:provider` | GitHub/GCloud/Sentry/Jira | Placeholder — `internal/integrations` é stub | 3 |
| `/payables` | Contas a pagar / ledger | **Funcional** (CRUD + pay/reopen) | 1 |
| `/billing`, `/billing/checkout` | Planos e assinatura Stripe | Placeholder — repensar fluxo sem webhook | 3 |
| `/internal` (admin) | Painel operador cross-tenant | Decisão de produto pendente | 4 |
| `/accept-invite`, onboarding | Convite / setup inicial | A decidir (deep link `nervum://`?) | 2 |
| `/colors` | Guia de design interno | Opcional, baixa prioridade | — |

Páginas do nervum-ui sem equivalente necessário no desktop: `LandingPage`
(marketing de SaaS — só faz sentido se o produto continuar com um site
público), chat (já era mockado no frontend original, sem backend real).

## Fases sugeridas

**Fase 1 — Núcleo local (fundação, já iniciada)**
Auth, Organizations, Environments, Entities/Relationships (mapa de sistemas
com canvas `@xyflow/react`), Profile, Organization settings. Dá um app usável
sozinho, sem nenhuma integração externa.

**Fase 2 — Colaboração e conhecimento**
Teams + papéis granulares, Users, Docs (wiki), Flows, Schemas (incluindo
import de DDL). Convites — definir se desktop multi-usuário faz sentido via
sync (ver Fase 4) ou se vira apenas "exportar/importar configuração".

**Fase 3 — Integrações externas**
GitHub, Google Cloud, Sentry, Jira (dashboard somente-leitura) com OAuth via
navegador do sistema + callback local; Billing/Stripe com checkout externo.
Maior módulo a portar (`dashboard.go` tinha ~34KB no Django).

**Fase 4 — Multi-dispositivo / multi-usuário real (decisão de produto)**
Se o produto precisa sincronizar entre máquinas/usuários da mesma
organização, este é o ponto de inflexão: adicionar uma camada de sync
(CRDT, ou um backend central mínimo) e aí sim `internaladmin` volta a fazer
sentido. Sem isso, o app permanece single-user/local por instalação.

## Como continuar

```bash
cd nervum-desktop
wails dev        # hot-reload do frontend + backend Go
wails build      # gera o .app (macOS) / binário distribuível
```

Para adicionar um módulo novo: criar o service em `internal/<modulo>/`,
registrá-lo em `app.go` (`NewApp` + lista de `Bind` em `main.go`), rodar
`wails generate module` para gerar os bindings TS, e consumir em
`frontend/src/app/pages/`.
