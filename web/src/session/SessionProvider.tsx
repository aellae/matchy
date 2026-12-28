import { useCallback, useEffect, useMemo, useState, type ReactNode } from 'react'
import * as accounts from '../api/accounts'
import { SESSION_CHANGED, setCsrfToken } from '../api/client'
import { SessionContext } from './session'

/** Knows who is signed in, and keeps up when that changes in another tab. */
export function SessionProvider({ children }: { children: ReactNode }) {
  const [user, setUser] = useState<accounts.User | null | undefined>(undefined)

  const accept = useCallback((session: accounts.Session) => {
    setCsrfToken(session.csrfToken)
    setUser(session.user)
  }, [])

  useEffect(() => {
    // Without an answer the visitor counts as signed out. The next thing they
    // try explains the problem.
    const load = () => void accounts.getSession().then(accept, () => setUser((known) => known ?? null))
    load()
    window.addEventListener(SESSION_CHANGED, load)
    return () => window.removeEventListener(SESSION_CHANGED, load)
  }, [accept])

  const value = useMemo(
    () => ({
      user,
      signIn: async (username: string, password: string) => accept(await accounts.signIn(username, password)),
      enter: accept,
      signOut: async () => {
        await accounts.signOut()
        accept({ user: null, csrfToken: '' })
      },
    }),
    [user, accept],
  )
  return <SessionContext value={value}>{children}</SessionContext>
}
