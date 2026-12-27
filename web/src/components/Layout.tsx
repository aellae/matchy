import { useState, type ReactNode } from 'react'
import { Link } from 'react-router'
import { ApiError } from '../api/client'
import { Logo } from '../mochi/marks'
import { useSession } from '../session/session'
import { Button, ButtonLink } from './Button'
import { Notice } from './Notice'

/** The frame of every page, including the error pages. */
export function Layout({ children }: { children: ReactNode }) {
  const { user, signOut } = useSession()
  const [busy, setBusy] = useState(false)
  const [problem, setProblem] = useState('')

  const leave = async () => {
    setBusy(true)
    setProblem('')
    try {
      await signOut()
    } catch (error) {
      setProblem(error instanceof ApiError ? error.message : 'Something went wrong. Please try again.')
    } finally {
      setBusy(false)
    }
  }

  return (
    <div className="flex min-h-dvh flex-col overflow-x-clip">
      <a
        href="#content"
        className="sr-only focus:not-sr-only focus:absolute focus:z-10 focus:m-3 focus:bg-night-high focus:p-3"
      >
        Skip to the content
      </a>
      <header className="flex items-center justify-between gap-3 px-4 py-3 sm:px-8">
        <Link to="/" className="shrink-0 rounded-xl">
          <Logo className="h-14 sm:h-16" />
        </Link>
        {/* Empty while we don't know yet, so that nothing flickers. */}
        <nav aria-label="Account" className="flex min-w-0 items-center gap-3">
          {user && (
            <>
              <Link to="/profile" className="truncate py-2 font-bold text-matcha underline underline-offset-4">
                {user.username}
              </Link>
              <Button look="quiet" size="small" busy={busy} onClick={() => void leave()}>
                Sign out
              </Button>
            </>
          )}
          {user === null && (
            <ButtonLink to="/sign-in" look="quiet" size="small">
              Sign in
            </ButtonLink>
          )}
        </nav>
      </header>
      <main
        id="content"
        tabIndex={-1}
        className="flex w-full max-w-5xl flex-1 flex-col justify-center gap-6 self-center px-4 py-8 outline-none sm:px-8"
      >
        {problem && <Notice kind="problem">{problem}</Notice>}
        {children}
      </main>
      <footer className="px-4 py-6 text-sm text-rice-dim sm:px-8">Matchy, a 42 school project.</footer>
    </div>
  )
}
