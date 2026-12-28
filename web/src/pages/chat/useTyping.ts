import { useCallback, useEffect, useRef, useState } from 'react'
import { tellTyping } from '../../api/chat'
import { useLiveEvents } from '../../live/live'

/** We tell them at most this often, and believe them a little longer than that. */
const every = 3000
const lasts = 5000

/** Whether the other is writing, and how to tell them that you are. */
export function useTyping(username: string) {
  const [theyType, setTheyType] = useState(false)
  const timer = useRef<ReturnType<typeof setTimeout>>(undefined)
  const told = useRef(-Infinity)

  useLiveEvents((event) => {
    if (event.username !== username) return
    if (event.kind === 'typing') {
      clearTimeout(timer.current)
      timer.current = setTimeout(() => setTheyType(false), lasts)
      setTheyType(true)
    }
    // Here is what they were writing.
    if (event.kind === 'message' && !event.message.mine) {
      clearTimeout(timer.current)
      setTheyType(false)
    }
  })
  useEffect(() => () => clearTimeout(timer.current), [])

  const typed = useCallback(() => {
    const now = performance.now()
    if (now - told.current < every) return
    told.current = now
    tellTyping(username).catch(() => {})
  }, [username])
  /** After sending, the next letter counts at once. */
  const sent = useCallback(() => {
    told.current = -Infinity
  }, [])
  return { theyType, typed, sent }
}
