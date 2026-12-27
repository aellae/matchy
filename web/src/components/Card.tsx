import type { ReactNode } from 'react'

export function Card({ children }: { children: ReactNode }) {
  return <section className="flex flex-col gap-5 rounded-3xl bg-night-raised p-5 sm:p-8">{children}</section>
}
