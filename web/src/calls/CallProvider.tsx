import { useCallback, useEffect, useState, useSyncExternalStore, type ReactNode } from 'react'
import { getPerson } from '../api/people'
import { useLiveEvents } from '../live/live'
import { useSession } from '../session/session'
import { CallContext } from './call'
import { CallWindow } from './CallWindow'
import { CallEngine } from './engine'

/** Calls ring on every page and go on while you move around the site. */
export function CallProvider({ children }: { children: ReactNode }) {
  const [engine] = useState(() => new CallEngine())
  const call = useSyncExternalStore(engine.subscribe, () => engine.now)
  const username = useSession().user?.username

  useLiveEvents((event) => {
    if (event.kind === 'call') engine.hear(event.username, event.signal, getPerson).catch(() => {})
  })
  // Signing out ends the call, and so does closing the page.
  useEffect(() => {
    const leave = () => engine.leave()
    window.addEventListener('pagehide', leave)
    return () => {
      window.removeEventListener('pagehide', leave)
      leave()
    }
  }, [engine, username])

  const ask = useCallback((who: Parameters<CallEngine['ask']>[0]) => engine.ask(who), [engine])
  return (
    <CallContext value={ask}>
      {children}
      {call && <CallWindow key={call.id} call={call} engine={engine} />}
    </CallContext>
  )
}
