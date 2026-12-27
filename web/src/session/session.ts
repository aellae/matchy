import { createContext, use } from 'react'
import type { User } from '../api/accounts'

export type SessionState = {
  /** undefined while we are still asking, null when nobody is signed in. */
  user: User | null | undefined
  signIn: (username: string, password: string) => Promise<void>
  signOut: () => Promise<void>
}

export const SessionContext = createContext<SessionState>({
  user: null,
  signIn: () => Promise.reject(new Error('no session provider')),
  signOut: () => Promise.reject(new Error('no session provider')),
})

export const useSession = () => use(SessionContext)
