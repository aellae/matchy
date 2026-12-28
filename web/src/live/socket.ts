import { SESSION_CHANGED } from '../api/client'
import type { LiveEvent } from '../api/live'

const longest = 8000
/** The server closes with this when nobody is signed in. The same as in hub.go. */
const signedOut = 4401

/** How long to wait before the next attempt: longer each time, and never quite the same. */
export const pause = (attempt: number, random = Math.random()) =>
  Math.min(longest, 500 * 2 ** attempt) * (0.5 + random / 2)

/** Keeps a line to the server open and comes back by itself. Returns how to stop. */
export function connect(onEvent: (event: LiveEvent) => void): () => void {
  let socket: WebSocket | null = null
  let timer: ReturnType<typeof setTimeout> | undefined
  let attempt = 0

  const close = () => {
    clearTimeout(timer)
    const old = socket
    socket = null
    // Chrome warns about closing a line that isn't open yet. That one closes
    // itself as soon as it opens.
    if (old?.readyState !== WebSocket.CONNECTING) old?.close()
  }
  const open = () => {
    close()
    const address = new URL('/api/live', window.location.href)
    address.protocol = address.protocol.replace('http', 'ws')
    const mine = new WebSocket(address)
    socket = mine
    mine.onopen = () => {
      if (socket !== mine) mine.close()
    }
    mine.onmessage = ({ data }) => {
      if (socket !== mine) return
      const event = JSON.parse(String(data)) as LiveEvent
      // Not when the line opens: the server may still say that nobody is signed in.
      if (event.kind === 'connected') attempt = 0
      onEvent(event)
    }
    mine.onclose = ({ code }) => {
      if (socket !== mine) return
      socket = null
      // Keeps trying even then: if it turns out somebody is signed in, the line
      // is needed, and if not, the provider stops it.
      if (code === signedOut) window.dispatchEvent(new Event(SESSION_CHANGED))
      timer = setTimeout(open, pause(attempt++))
    }
  }
  const online = () => {
    attempt = 0
    if (socket?.readyState !== WebSocket.OPEN) open()
  }
  // Firefox logs an error if a page leaves with its socket open. A page that
  // comes back from the browser's memory connects again.
  const shown = (event: PageTransitionEvent) => {
    if (event.persisted) open()
  }
  window.addEventListener('online', online)
  window.addEventListener('pagehide', close)
  window.addEventListener('beforeunload', close)
  window.addEventListener('pageshow', shown)
  open()
  return () => {
    window.removeEventListener('online', online)
    window.removeEventListener('pagehide', close)
    window.removeEventListener('beforeunload', close)
    window.removeEventListener('pageshow', shown)
    close()
  }
}
