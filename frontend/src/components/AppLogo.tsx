import {cn} from '@/lib/utils'

interface AppLogoProps {
  className?: string
}

const LOGO_WIDTH = 400
const LOGO_HEIGHT = 110

/**
 * Wordmark "Nervum" aplicado como máscara CSS sobre `public/logo.svg`, para
 * herdar a cor do tema (bg-primary) em vez de ter a cor fixa no arquivo —
 * mesma técnica usada em nervum-ui/src/app/components/AppLogo.tsx.
 */
export function AppLogo({className}: AppLogoProps) {
  return (
    <span
      role="img"
      aria-label="Nervum"
      className={cn('inline-block shrink-0 bg-primary', className ?? 'h-6 w-auto')}
      style={{
        aspectRatio: `${LOGO_WIDTH} / ${LOGO_HEIGHT}`,
        maskImage: 'url(/logo.svg)',
        WebkitMaskImage: 'url(/logo.svg)',
        maskRepeat: 'no-repeat',
        WebkitMaskRepeat: 'no-repeat',
        maskSize: 'contain',
        WebkitMaskSize: 'contain',
        maskPosition: 'center',
        WebkitMaskPosition: 'center',
      }}
    />
  )
}
