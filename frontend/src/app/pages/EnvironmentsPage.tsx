import {useEffect, useState} from 'react'
import {Link} from 'react-router-dom'
import {Create, List} from '../../../wailsjs/go/environments/Service'
import type {models} from '../../../wailsjs/go/models'
import {useAuth} from '@/context/AuthContext'
import {Button} from '@/components/ui/button'
import {Input} from '@/components/ui/input'
import {Card, CardContent, CardHeader, CardTitle} from '@/components/ui/card'

export function EnvironmentsPage() {
  const {user} = useAuth()
  const [environments, setEnvironments] = useState<models.Environment[]>([])
  const [name, setName] = useState('')
  const [loading, setLoading] = useState(true)

  async function refresh() {
    if (!user) return
    const list = await List(user.organizationId)
    setEnvironments(list ?? [])
  }

  useEffect(() => {
    refresh().finally(() => setLoading(false))
  }, [user])

  async function handleCreate(e: React.FormEvent) {
    e.preventDefault()
    if (!user || !name.trim()) return
    await Create({organizationId: user.organizationId, name})
    setName('')
    await refresh()
  }

  return (
    <div className="flex flex-col gap-6 p-6">
      <form className="flex gap-2" onSubmit={handleCreate}>
        <Input placeholder="Nome do ambiente (ex: production)" value={name} onChange={(e) => setName(e.target.value)} />
        <Button type="submit">Novo ambiente</Button>
      </form>

      {loading ? (
        <p className="text-sm text-muted-foreground">Carregando...</p>
      ) : (
        <div className="grid grid-cols-1 gap-4 sm:grid-cols-2 lg:grid-cols-3">
          {environments.map((env) => (
            <Link key={env.id} to={`/environments/${env.id}`}>
              <Card className="transition-colors hover:border-primary">
                <CardHeader>
                  <CardTitle>{env.name}</CardTitle>
                </CardHeader>
                <CardContent>
                  <p className="text-sm text-muted-foreground">{env.description || 'Sem descrição'}</p>
                  <p className="mt-2 text-xs uppercase text-muted-foreground">{env.status}</p>
                </CardContent>
              </Card>
            </Link>
          ))}
          {environments.length === 0 && (
            <p className="text-sm text-muted-foreground">Nenhum ambiente ainda. Crie o primeiro acima.</p>
          )}
        </div>
      )}
    </div>
  )
}
