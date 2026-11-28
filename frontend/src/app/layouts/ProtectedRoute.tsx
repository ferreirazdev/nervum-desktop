import {Navigate, Outlet} from 'react-router-dom'
import {useAuth} from '@/context/AuthContext'

export function ProtectedRoute() {
  const {user, loading} = useAuth()

  if (loading) return <div className="flex h-full items-center justify-center text-sm text-muted-foreground">Carregando...</div>
  if (!user) return <Navigate to="/login" replace />

  return <Outlet />
}
