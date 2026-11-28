import {Link} from 'react-router-dom'
import type {ReactNode} from 'react'
import {AppLogo} from '@/components/AppLogo'

interface AuthLayoutProps {
  children: ReactNode
}

/**
 * Layout "split screen" das telas públicas de autenticação (login/registro),
 * clonado do visual de nervum-ui/src/features/auth/pages/LoginPage.tsx:
 * logo no canto superior esquerdo, formulário centralizado à esquerda, e um
 * painel decorativo à direita (visível a partir de lg) no lugar do preview
 * ao vivo do mapa de ambientes (MapPageDemo), que ainda não existe aqui.
 */
export function AuthLayout({children}: AuthLayoutProps) {
  return (
    <div className="flex min-h-screen bg-background">
      <div className="flex flex-1 flex-col p-6 lg:p-10">
        <Link to="/login" className="self-start">
          <AppLogo className="h-6 w-auto" />
        </Link>
        <div className="flex flex-1 flex-col items-center justify-center">
          <div className="w-full max-w-md">{children}</div>
        </div>
      </div>

      <div className="hidden flex-1 lg:flex">
        <AuthShowcasePanel />
      </div>
    </div>
  )
}

function AuthShowcasePanel() {
  return (
    <div className="relative h-full w-full overflow-hidden bg-gradient-to-br from-[#0b1220] via-[#0e1a2b] to-[#09090b]">
      <svg
        className="absolute inset-0 h-full w-full opacity-70"
        viewBox="0 0 600 800"
        fill="none"
        xmlns="http://www.w3.org/2000/svg"
      >
        <g stroke="var(--color-primary)" strokeOpacity="0.35" strokeWidth="1.5">
          <line x1="120" y1="160" x2="300" y2="260" />
          <line x1="300" y1="260" x2="480" y2="180" />
          <line x1="300" y1="260" x2="260" y2="440" />
          <line x1="260" y1="440" x2="420" y2="520" />
          <line x1="260" y1="440" x2="110" y2="560" />
          <line x1="420" y1="520" x2="480" y2="680" />
        </g>
        <g fill="var(--color-primary)">
          <circle cx="120" cy="160" r="7" />
          <circle cx="480" cy="180" r="5" fillOpacity="0.7" />
          <circle cx="300" cy="260" r="9" />
          <circle cx="260" cy="440" r="7" />
          <circle cx="420" cy="520" r="5" fillOpacity="0.7" />
          <circle cx="110" cy="560" r="5" fillOpacity="0.7" />
          <circle cx="480" cy="680" r="6" fillOpacity="0.8" />
        </g>
      </svg>

      <div className="relative flex h-full flex-col items-start justify-end gap-3 p-12">
        <AppLogo className="h-10 w-auto" />
        <p className="max-w-sm text-sm text-muted-foreground">
          Mapeie serviços, bancos e filas, documente decisões e acompanhe a saúde da sua
          infraestrutura — tudo num só lugar, sem depender de um servidor remoto.
        </p>
      </div>
    </div>
  )
}
