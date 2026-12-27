import type { ReactNode } from 'react'
import { Link } from 'react-router'

/** The frame of every page, including the error pages. */
export function Layout({ children }: { children: ReactNode }) {
  return (
    <div className="flex min-h-dvh flex-col">
      <header className="px-4 py-4 sm:px-8">
        <Link to="/" className="text-xl font-bold text-matcha">
          Matchy
        </Link>
      </header>
      <main className="flex w-full max-w-3xl flex-1 flex-col justify-center gap-4 self-center px-4 py-8 sm:px-8">
        {children}
      </main>
      <footer className="px-4 py-6 text-sm text-rice-dim sm:px-8">Matchy, a 42 school project.</footer>
    </div>
  )
}
