import {useAuth} from '@/context/AuthContext'
import {Card, CardContent, CardHeader, CardTitle} from '@/components/ui/card'

export function DashboardPage() {
  const {user} = useAuth()

  return (
    <div className="p-6">
      <Card>
        <CardHeader>
          <CardTitle>Bem-vindo, {user?.fullName || user?.email}</CardTitle>
        </CardHeader>
        <CardContent>
          <p className="text-sm text-muted-foreground">
            Este dashboard vai agregar os cartões de GitHub, Google Cloud, Sentry e Jira
            (ver <code>internal/integrations</code>) assim que cada integração for portada. Fase 3 do roadmap.
          </p>
        </CardContent>
      </Card>
    </div>
  )
}
