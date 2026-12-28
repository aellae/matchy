import { useCallback, useEffect, useMemo, useRef, useState, type ReactNode } from 'react'
import { getUnread, isPassing, type LiveEvent, type Unread } from '../api/live'
import { useSession } from '../session/session'
import { LiveContext, nothing } from './live'
import { connect } from './socket'

/** One line to the server for the whole site, while somebody is signed in. */
export function LiveProvider({ children }: { children: ReactNode }) {
  const { user } = useSession()
  const username = user?.username
  const [state, setState] = useState<{ of?: string; unread: Unread }>({ unread: nothing })
  const listeners = useRef(new Set<(event: LiveEvent) => void>())

  const subscribe = useCallback((listener: (event: LiveEvent) => void) => {
    listeners.current.add(listener)
    return () => void listeners.current.delete(listener)
  }, [])
  const setUnread = useCallback((unread: Unread) => setState({ of: username, unread }), [username])

  useEffect(() => {
    if (!username) return
    let current = true
    // The count always comes from the server, so it can't drift.
    const count = () => getUnread().then((unread) => current && setUnread(unread), () => {})
    const disconnect = connect((event) => {
      if (!isPassing(event)) void count()
      for (const listener of listeners.current) listener(event)
    })
    return () => {
      current = false
      disconnect()
    }
  }, [username, setUnread])

  // Never the count of the account that was here before.
  const unread = username && state.of === username ? state.unread : nothing
  const value = useMemo(() => ({ unread, setUnread, subscribe }), [unread, setUnread, subscribe])
  return <LiveContext value={value}>{children}</LiveContext>
}
