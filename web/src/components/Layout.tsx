import { useState, type ReactNode } from 'react'
import { Link, NavLink } from 'react-router'
import { ApiError } from '../api/client'
import { LanguageChoice } from '../i18n/LanguageChoice'
import { Logo } from '../mochi/marks'
import { useSession } from '../session/session'
import { useLive } from '../live/live'
import { Button, ButtonLink } from './Button'
import { Toasts } from './Toasts'
import { Notice } from './Notice'
import { t } from '../i18n/t'

const places = [
  { to: '/browse', label: t('Meet') },
  { to: '/search', label: t('Search') },
  { to: '/map', label: t('Map') },
  { to: '/activity', label: t('Activity') },
  { to: '/chat', label: t('Chat'), count: 'messages' },
  { to: '/news', label: t('News'), count: 'notifications' },
] as const

const Count = ({ n }: { n: number }) => (
  // On a phone it sits on the corner of the word: beside it, the menu would need a second row.
  <span className="blob bg-sakura px-1.5 text-xs font-extrabold text-ink max-sm:absolute max-sm:-top-1 max-sm:-right-1 sm:ml-1.5 sm:px-2 sm:text-sm">
    {n > 99 ? '99+' : n}
    <span className="sr-only"> {t('unread')}</span>
  </span>
)

/** The frame of every page, including the error pages. */
export function Layout({ children }: { children: ReactNode }) {
  const { user, signOut } = useSession()
  const { unread } = useLive()
  const [busy, setBusy] = useState(false)
  const [problem, setProblem] = useState('')

  const leave = async () => {
    setBusy(true)
    setProblem('')
    try {
      await signOut()
    } catch (error) {
      setProblem(error instanceof ApiError ? error.message : t('Something went wrong. Please try again.'))
    } finally {
      setBusy(false)
    }
  }

  return (
    <div className="flex min-h-dvh flex-col overflow-x-clip">
      <a
        href="#content"
        className="sr-only focus:not-sr-only focus:absolute focus:z-10 focus:m-3 focus:bg-cream-high focus:p-3"
      >
        {t('Skip to the content')}
      </a>
      {/* A chat fills the screen of a phone, and the footer comes after it. */}
      <div className="flex flex-1 flex-col max-md:has-data-fills-screen:h-dvh max-md:has-data-fills-screen:min-h-120 max-md:has-data-fills-screen:flex-none">
      <header className="flex flex-wrap items-center justify-between gap-x-6 gap-y-1 px-4 py-2 sm:px-8 sm:py-3">
        <Link to="/" className="shrink-0 rounded-xl">
          <Logo className="h-12 sm:h-16" />
        </Link>
        {/* Empty while we don't know yet, so that nothing flickers. */}
        <nav aria-label={t('Account')} className="flex min-w-0 flex-1 items-center justify-end gap-3 md:order-last md:flex-initial">
          {user && (
            <>
              <Link to="/profile" className="truncate py-2 font-bold text-matcha-deep underline underline-offset-4">
                {user.username}
              </Link>
              <Button look="quiet" size="small" busy={busy} onClick={() => void leave()}>
                {t('Sign out')}
              </Button>
            </>
          )}
          {user === null && (
            <ButtonLink to="/sign-in" look="quiet" size="small">
              {t('Sign in')}
            </ButtonLink>
          )}
        </nav>
        {user && (
          <nav aria-label={t('Main')} className="order-last flex w-full flex-wrap text-sm max-sm:justify-between sm:gap-x-1 sm:text-base md:order-none md:w-auto md:flex-1">
            {places.map(({ to, label, ...rest }) => {
              const count = 'count' in rest ? rest.count : undefined
              return (
              <NavLink
                key={to}
                to={to}
                className="blob relative flex min-h-11 items-center px-1.5 font-bold sm:px-3 hover:bg-cream-high aria-[current=page]:bg-matcha"
              >
                {label}
                {count !== undefined && unread[count] > 0 && <Count n={unread[count]} />}
              </NavLink>
              )
            })}
          </nav>
        )}
      </header>
      <main
        id="content"
        tabIndex={-1}
        className="flex w-full max-w-5xl flex-1 flex-col justify-center gap-6 self-center px-4 py-8 outline-none max-md:has-data-fills-screen:min-h-0 max-md:has-data-fills-screen:py-3 sm:px-8"
      >
        {problem && <Notice kind="problem">{problem}</Notice>}
        {children}
      </main>
      </div>
      {user && <Toasts />}
      <footer className="flex flex-wrap items-center justify-between gap-x-6 gap-y-2 px-4 py-6 text-sm text-ink-dim sm:px-8">
        <p>{t('Matchy, a 42 school project.')}</p>
        <LanguageChoice />
      </footer>
    </div>
  )
}
