import { act, renderHook } from '@testing-library/react'
import type { ReactNode } from 'react'
import { afterEach, beforeEach, expect, test, vi } from 'vitest'
import type { LiveEvent } from '../../api/live'
import { LiveContext, nothing } from '../../live/live'
import { useTyping } from './useTyping'

let tell: (event: LiveEvent) => void
const wrapper = ({ children }: { children: ReactNode }) => (
  <LiveContext value={{ unread: nothing, setUnread: () => {}, subscribe: (listener) => ((tell = listener), () => {}) }}>{children}</LiveContext>
)
const hear = (event: LiveEvent) => act(() => tell(event))
const message = { id: 1, mine: false, text: 'hi', at: '' }

beforeEach(() => void vi.useFakeTimers())
afterEach(() => void vi.useRealTimers())

test('they stop typing after a while, or when the message is here', () => {
  const { result } = renderHook(() => useTyping('momo'), { wrapper })
  hear({ kind: 'typing', username: 'eve' })
  expect(result.current.theyType).toBe(false)
  hear({ kind: 'typing', username: 'momo' })
  expect(result.current.theyType).toBe(true)
  act(() => vi.advanceTimersByTime(4000))
  hear({ kind: 'typing', username: 'momo' })
  act(() => vi.advanceTimersByTime(4000))
  expect(result.current.theyType).toBe(true)
  act(() => vi.advanceTimersByTime(1000))
  expect(result.current.theyType).toBe(false)

  hear({ kind: 'typing', username: 'momo' })
  hear({ kind: 'message', username: 'momo', message: { ...message, mine: true } })
  expect(result.current.theyType).toBe(true)
  hear({ kind: 'message', username: 'momo', message })
  expect(result.current.theyType).toBe(false)
})

test('typing is told now and then, not at every letter', () => {
  const fetch = vi.fn(async () => new Response(null, { status: 204 }))
  vi.stubGlobal('fetch', fetch)
  const { result } = renderHook(() => useTyping('momo'), { wrapper })
  for (let letter = 0; letter < 10; letter++) result.current.typed()
  expect(fetch).toHaveBeenCalledTimes(1)
  vi.advanceTimersByTime(3000)
  result.current.typed()
  expect(fetch).toHaveBeenCalledTimes(2)
  result.current.sent()
  result.current.typed()
  expect(fetch).toHaveBeenCalledTimes(3)
})
