import {Card, CardContent, CardDescription, CardHeader, CardTitle} from '@/components/ui/card'

interface PlaceholderPageProps {
  title: string
  phase: string
  description: string
}

/**
 * Página ainda não portada — serve de marcador de posição na navegação
 * enquanto o módulo correspondente (ver internal/<modulo>/service.go) ganha
 * lógica de negócio e esta página passa a consumi-la via wailsjs/go/<modulo>.
 */
export function PlaceholderPage({title, phase, description}: PlaceholderPageProps) {
  return (
    <div className="p-6">
      <Card>
        <CardHeader>
          <CardTitle>{title}</CardTitle>
          <CardDescription>{phase}</CardDescription>
        </CardHeader>
        <CardContent>
          <p className="text-sm text-muted-foreground">{description}</p>
        </CardContent>
      </Card>
    </div>
  )
}
