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
  <span className="blob ml-1.5 bg-sakura px-2 text-sm font-extrabold text-night">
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
        className="sr-only focus:not-sr-only focus:absolute focus:z-10 focus:m-3 focus:bg-night-high focus:p-3"
      >
        {t('Skip to the content')}
      </a>
      <header className="flex flex-wrap items-center justify-between gap-x-6 gap-y-1 px-4 py-3 sm:px-8">
        <Link to="/" className="shrink-0 rounded-xl">
          <Logo className="h-14 sm:h-16" />
        </Link>
        {/* Empty while we don't know yet, so that nothing flickers. */}
        <nav aria-label={t('Account')} className="flex md:order-last min-w-0 items-center gap-3">
          {user && (
            <>
              <Link to="/profile" className="truncate py-2 font-bold text-matcha underline underline-offset-4">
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
          <nav aria-label={t('Main')} className="order-last flex w-full flex-wrap gap-x-3 text-sm sm:gap-x-5 sm:text-base md:order-none md:w-auto md:flex-1">
            {places.map(({ to, label, ...rest }) => {
              const count = 'count' in rest ? rest.count : undefined
              return (
              <NavLink
                key={to}
                to={to}
                className="flex min-h-11 items-center font-bold underline-offset-8 aria-[current=page]:text-matcha aria-[current=page]:underline"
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
        className="flex w-full max-w-5xl flex-1 flex-col justify-center gap-6 self-center px-4 py-8 outline-none sm:px-8"
      >
        {problem && <Notice kind="problem">{problem}</Notice>}
        {children}
      </main>
      {user && <Toasts />}
      <footer className="flex flex-wrap items-center justify-between gap-x-6 gap-y-2 px-4 py-6 text-sm text-rice-dim sm:px-8">
        <p>{t('Matchy, a 42 school project.')}</p>
        <LanguageChoice />
      </footer>
    </div>
  )
}
