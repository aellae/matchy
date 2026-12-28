import { createContext, use, useEffect, useRef } from 'react'
import type { LiveEvent, Unread } from '../api/live'

export type LiveState = {
  unread: Unread
  setUnread: (unread: Unread) => void
  /** Hears every event until the returned function is called. */
  subscribe: (listener: (event: LiveEvent) => void) => () => void
}

export const nothing: Unread = { notifications: 0, messages: 0 }

export const LiveContext = createContext<LiveState>({
  unread: nothing,
  setUnread: () => {},
  subscribe: () => () => {},
})

export const useLive = () => use(LiveContext)

/** Calls the listener for every event while the component is on the page. */
export function useLiveEvents(listener: (event: LiveEvent) => void) {
  const { subscribe } = useLive()
  const latest = useRef(listener)
  useEffect(() => {
    latest.current = listener
  })
  useEffect(() => subscribe((event) => latest.current(event)), [subscribe])
}
