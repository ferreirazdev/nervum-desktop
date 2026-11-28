import * as React from 'react'
import {cva, type VariantProps} from 'class-variance-authority'
import {cn} from '@/lib/utils'

const badgeVariants = cva('inline-flex items-center rounded-full px-2 py-0.5 text-xs font-medium', {
  variants: {
    variant: {
      default: 'bg-primary text-primary-foreground',
      outline: 'border border-border text-foreground',
      success: 'bg-emerald-500/15 text-emerald-600',
      warning: 'bg-amber-500/15 text-amber-600',
      destructive: 'bg-destructive/15 text-destructive',
    },
  },
  defaultVariants: {variant: 'default'},
})

export function Badge({className, variant, ...props}: React.HTMLAttributes<HTMLSpanElement> & VariantProps<typeof badgeVariants>) {
  return <span className={cn(badgeVariants({variant}), className)} {...props} />
}
