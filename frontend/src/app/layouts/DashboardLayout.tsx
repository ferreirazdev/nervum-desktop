import {NavLink, Outlet} from 'react-router-dom'
import {
  LayoutDashboard,
  Boxes,
  Share2,
  Database,
  BookOpen,
  Building2,
  Users,
  UserCircle,
  Plug,
  Wallet,
  CreditCard,
} from 'lucide-react'
import {cn} from '@/lib/utils'
import {useAuth} from '@/context/AuthContext'
import {Button} from '@/components/ui/button'

const NAV_ITEMS = [
  {to: '/dashboard', label: 'Dashboard', icon: LayoutDashboard},
  {to: '/environments', label: 'Ambientes', icon: Boxes},
  {to: '/flows', label: 'Fluxos', icon: Share2},
  {to: '/schemas', label: 'Schemas', icon: Database},
  {to: '/docs', label: 'Docs', icon: BookOpen},
  {to: '/teams', label: 'Times', icon: Users},
  {to: '/users', label: 'Usuários', icon: UserCircle},
  {to: '/integrations', label: 'Integrações', icon: Plug},
  {to: '/payables', label: 'Contas a pagar', icon: Wallet},
  {to: '/organization', label: 'Organização', icon: Building2},
  {to: '/billing', label: 'Plano', icon: CreditCard},
]

export function DashboardLayout() {
  const {user, logout} = useAuth()

  return (
    <div className="flex h-full">
      <aside className="flex w-56 shrink-0 flex-col border-r border-border p-3">
        <div className="mb-4 px-2 text-lg font-semibold">Nervum</div>
        <nav className="flex flex-1 flex-col gap-1">
          {NAV_ITEMS.map(({to, label, icon: Icon}) => (
            <NavLink
              key={to}
              to={to}
              className={({isActive}) =>
                cn(
                  'flex items-center gap-2 rounded-md px-2 py-1.5 text-sm text-muted-foreground hover:bg-muted hover:text-foreground',
                  isActive && 'bg-muted text-foreground',
                )
              }
            >
              <Icon className="h-4 w-4" />
              {label}
            </NavLink>
          ))}
        </nav>
        <div className="flex flex-col gap-2 border-t border-border pt-3">
          <NavLink to="/profile" className="px-2 text-sm text-muted-foreground hover:text-foreground">
            {user?.fullName || user?.email}
          </NavLink>
          <Button variant="outline" size="sm" onClick={() => logout()}>
            Sair
          </Button>
        </div>
      </aside>
      <main className="flex-1 overflow-auto">
        <Outlet />
      </main>
    </div>
  )
}
