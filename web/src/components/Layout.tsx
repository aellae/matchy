import type { ReactNode } from 'react'
import { Link } from 'react-router'
import { Logo } from '../mochi/marks'

/** The frame of every page, including the error pages. */
export function Layout({ children }: { children: ReactNode }) {
  return (
    <div className="flex min-h-dvh flex-col overflow-x-clip">
      <a
        href="#content"
        className="sr-only focus:not-sr-only focus:absolute focus:z-10 focus:m-3 focus:bg-night-high focus:p-3"
      >
        Skip to the content
      </a>
      <header className="flex items-center px-4 py-3 sm:px-8">
        <Link to="/" className="rounded-xl">
          <Logo className="h-14 sm:h-16" />
        </Link>
      </header>
      <main
        id="content"
        tabIndex={-1}
        className="flex w-full max-w-5xl flex-1 flex-col justify-center gap-6 self-center px-4 py-8 outline-none sm:px-8"
      >
        {children}
      </main>
      <footer className="px-4 py-6 text-sm text-rice-dim sm:px-8">Matchy, a 42 school project.</footer>
    </div>
  )
}
