import {HashRouter, Navigate, Route, Routes} from 'react-router-dom'
import {AuthProvider} from '@/context/AuthContext'
import {AppLayout} from '@/app/layouts/AppLayout'
import {DashboardLayout} from '@/app/layouts/DashboardLayout'
import {ProtectedRoute} from '@/app/layouts/ProtectedRoute'
import {LoginPage} from '@/app/pages/LoginPage'
import {RegisterPage} from '@/app/pages/RegisterPage'
import {DashboardPage} from '@/app/pages/DashboardPage'
import {EnvironmentsPage} from '@/app/pages/EnvironmentsPage'
import {PayablesPage} from '@/app/pages/PayablesPage'
import {PlaceholderPage} from '@/app/pages/Placeholder'

// HashRouter em vez de BrowserRouter: o asset server do Wails serve a SPA a
// partir de um único index.html sem um servidor HTTP "de verdade" por trás,
// então rotas com histórico (BrowserRouter) quebrariam o F5 / deep link.
function App() {
  return (
    <AuthProvider>
      <HashRouter>
        <Routes>
          <Route element={<AppLayout />}>
            <Route path="/login" element={<LoginPage />} />
            <Route path="/register" element={<RegisterPage />} />
          </Route>

          <Route element={<ProtectedRoute />}>
            <Route element={<DashboardLayout />}>
              <Route path="/dashboard" element={<DashboardPage />} />
              <Route path="/environments" element={<EnvironmentsPage />} />
              <Route
                path="/environments/:envId"
                element={<PlaceholderPage title="Mapa do ambiente" phase="Fase 1" description="Canvas @xyflow/react com os nós (Entity) e arestas (Relationship) do ambiente. Próximo passo deste módulo." />}
              />
              <Route
                path="/flows"
                element={<PlaceholderPage title="Fluxos" phase="Fase 2" description="Lista de fluxogramas de processo (internal/flows, ainda stub)." />}
              />
              <Route
                path="/flows/:flowId"
                element={<PlaceholderPage title="Editor de fluxo" phase="Fase 2" description="Editor de grafo do fluxo (kind: step/decision/external/queue/actor)." />}
              />
              <Route
                path="/schemas"
                element={<PlaceholderPage title="Schemas" phase="Fase 2" description="Lista de diagramas de banco de dados (internal/schemas, ainda stub)." />}
              />
              <Route
                path="/schemas/:schemaId"
                element={<PlaceholderPage title="Editor de schema" phase="Fase 2" description="Editor ER + import de DDL SQL." />}
              />
              <Route
                path="/docs"
                element={<PlaceholderPage title="Docs" phase="Fase 2" description="Wiki interna (internal/docs, ainda stub)." />}
              />
              <Route
                path="/docs/:docId"
                element={<PlaceholderPage title="Editor de documento" phase="Fase 2" description="Editor Markdown com menções a entidades." />}
              />
              <Route
                path="/organization"
                element={<PlaceholderPage title="Organização" phase="Fase 1" description="Dados da organização local (internal/organizations já tem Get/Update)." />}
              />
              <Route
                path="/teams"
                element={<PlaceholderPage title="Times" phase="Fase 2" description="CRUD de times e papéis granulares (internal/teams, ainda stub)." />}
              />
              <Route
                path="/users"
                element={<PlaceholderPage title="Usuários" phase="Fase 2" description="Gestão de usuários da organização local." />}
              />
              <Route
                path="/profile"
                element={<PlaceholderPage title="Perfil" phase="Fase 1" description="Dados pessoais do usuário logado." />}
              />
              <Route
                path="/integrations"
                element={<PlaceholderPage title="Integrações" phase="Fase 3" description="GitHub, Google Cloud, Sentry, Jira — OAuth via browser externo + callback local (internal/integrations, ainda stub)." />}
              />
              <Route
                path="/integrations/:provider"
                element={<PlaceholderPage title="Gerenciar integração" phase="Fase 3" description="Tela de configuração de uma integração específica." />}
              />
              <Route path="/payables" element={<PayablesPage />} />
              <Route
                path="/billing"
                element={<PlaceholderPage title="Plano" phase="Fase 3" description="Checkout/portal Stripe abertos no navegador do sistema (internal/billing, ainda stub)." />}
              />
              <Route
                path="/internal"
                element={<PlaceholderPage title="Admin interno" phase="Fase 4 (decisão pendente)" description="Só faz sentido havendo backend central de licenciamento/sync — ver internal/internaladmin." />}
              />
            </Route>
          </Route>

          <Route path="/" element={<Navigate to="/dashboard" replace />} />
          <Route path="*" element={<Navigate to="/dashboard" replace />} />
        </Routes>
      </HashRouter>
    </AuthProvider>
  )
}

export default App
