import {useEffect, useState} from 'react'
import {ListEntries, Pay, Reopen} from '../../../wailsjs/go/payables/Service'
import type {payables} from '../../../wailsjs/go/models'
import {useAuth} from '@/context/AuthContext'
import {Badge} from '@/components/ui/badge'
import {Button} from '@/components/ui/button'
import {Card, CardContent} from '@/components/ui/card'

function formatCents(cents: number, currency: string) {
  return new Intl.NumberFormat('pt-BR', {style: 'currency', currency}).format(cents / 100)
}

export function PayablesPage() {
  const {user} = useAuth()
  const [entries, setEntries] = useState<payables.EntryWithAccount[]>([])
  const [loading, setLoading] = useState(true)

  async function refresh() {
    if (!user) return
    const list = await ListEntries(user.organizationId)
    setEntries(list ?? [])
  }

  useEffect(() => {
    refresh().finally(() => setLoading(false))
  }, [user])

  async function toggle(entry: payables.EntryWithAccount) {
    if (entry.status === 'paid') {
      await Reopen(entry.id)
    } else {
      await Pay(entry.id)
    }
    await refresh()
  }

  if (loading) return <p className="p-6 text-sm text-muted-foreground">Carregando...</p>

  return (
    <div className="flex flex-col gap-3 p-6">
      {entries.length === 0 && (
        <p className="text-sm text-muted-foreground">
          Nenhuma conta cadastrada ainda. O formulário de criação de contas (PayableAccount) é o próximo passo deste módulo.
        </p>
      )}
      {entries.map((entry) => (
        <Card key={entry.id}>
          <CardContent className="flex items-center justify-between py-3">
            <div>
              <p className="font-medium">{entry.accountName}</p>
              <p className="text-xs text-muted-foreground">
                Vencimento {entry.dueDate} · {entry.period}
              </p>
            </div>
            <div className="flex items-center gap-3">
              <span className="font-mono text-sm">{formatCents(entry.amountCents, entry.accountCurrency)}</span>
              <Badge variant={entry.status === 'paid' ? 'success' : 'warning'}>{entry.status}</Badge>
              <Button size="sm" variant="outline" onClick={() => toggle(entry)}>
                {entry.status === 'paid' ? 'Reabrir' : 'Marcar pago'}
              </Button>
            </div>
          </CardContent>
        </Card>
      ))}
    </div>
  )
}
