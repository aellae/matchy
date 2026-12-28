import type { ButtonHTMLAttributes, ReactNode } from 'react'
import { Link } from 'react-router'

type Look = 'main' | 'squish' | 'quiet' | 'danger'

const looks: Record<Look, string> = {
  main: 'brush bg-matcha text-ink',
  // Only for squishing someone: pink belongs to the other person.
  squish: 'brush [--line:var(--color-sakura-line)] bg-sakura text-ink',
  quiet: 'bg-cream-raised border-2 border-ink-dim text-ink',
  danger: 'bg-cream-raised border-2 border-sakura-deep text-sakura-deep',
}

type Size = 'normal' | 'small'
const sizes: Record<Size, string> = { normal: 'min-h-12 px-6 py-2 text-lg', small: 'min-h-11 px-4 py-1 text-base' }

const shape = (look: Look, size: Size) =>
  `blob squash inline-flex shrink-0 items-center justify-center gap-2 font-extrabold ${sizes[size]} ${looks[look]}`

type Props = ButtonHTMLAttributes<HTMLButtonElement> & {
  look?: Look
  size?: Size
  /** Shows that work is going on and refuses more clicks. */
  busy?: boolean
}

export function Button({ look = 'main', size = 'normal', busy = false, type = 'button', disabled, className = '', children, ...rest }: Props) {
  return (
    <button
      type={type}
      disabled={disabled || busy}
      aria-busy={busy || undefined}
      className={`${shape(look, size)} cursor-pointer disabled:cursor-not-allowed disabled:opacity-60 ${className}`}
      {...rest}
    >
      {look === 'danger' && <span aria-hidden="true">!</span>}
      {children}
    </button>
  )
}

type LinkProps = { to: string; look?: Look; size?: Size; children: ReactNode }

/** A link to another page that looks like a button. */
export function ButtonLink({ to, look = 'main', size = 'normal', children }: LinkProps) {
  return (
    <Link to={to} className={shape(look, size)}>
      {children}
    </Link>
  )
}
