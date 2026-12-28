import type { ReactNode } from 'react'

/** A message about the whole page or form. Problems are announced at once. */
export function Notice({ kind, children }: { kind: 'good' | 'problem'; children: ReactNode }) {
  const problem = kind === 'problem'
  return (
    <div
      role={problem ? 'alert' : 'status'}
      className={`flex gap-3 rounded-2xl border-2 bg-cream-raised px-4 py-3 ${problem ? 'border-sakura-deep' : 'border-matcha-deep'}`}
    >
      <span aria-hidden="true" className={`font-title font-bold ${problem ? 'text-sakura-deep' : 'text-matcha-deep'}`}>
        {problem ? '!' : '✓'}
      </span>
      <div>{children}</div>
    </div>
  )
}
