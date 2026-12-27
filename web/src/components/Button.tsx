import type { ButtonHTMLAttributes, ReactNode } from 'react'
import { Link } from 'react-router'

type Look = 'main' | 'squish' | 'quiet' | 'danger'

const looks: Record<Look, string> = {
  main: 'brush bg-matcha text-night',
  // Only for squishing someone: pink belongs to the other person.
  squish: 'brush [--line:var(--color-sakura-line)] bg-sakura text-night',
  quiet: 'border-2 border-rice-dim text-rice',
  danger: 'border-2 border-sakura-line text-sakura-line',
}

const shape = (look: Look) =>
  `blob squash inline-flex min-h-12 items-center justify-center gap-2 px-6 py-2 text-lg font-extrabold ${looks[look]}`

type Props = ButtonHTMLAttributes<HTMLButtonElement> & {
  look?: Look
  /** Shows that work is going on and refuses more clicks. */
  busy?: boolean
}

export function Button({ look = 'main', busy = false, type = 'button', disabled, className = '', children, ...rest }: Props) {
  return (
    <button
      type={type}
      disabled={disabled || busy}
      aria-busy={busy || undefined}
      className={`${shape(look)} cursor-pointer disabled:cursor-not-allowed disabled:opacity-60 ${className}`}
      {...rest}
    >
      {look === 'danger' && <span aria-hidden="true">!</span>}
      {children}
    </button>
  )
}

/** A link to another page that looks like a button. */
export function ButtonLink({ to, look = 'main', children }: { to: string; look?: Look; children: ReactNode }) {
  return (
    <Link to={to} className={shape(look)}>
      {children}
    </Link>
  )
}
