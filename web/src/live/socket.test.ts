import { expect, test, vi } from 'vitest'
import { SESSION_CHANGED } from '../api/client'
import { connect, pause } from './socket'

test('waits longer each time, with a limit', () => {
  expect(pause(0, 1)).toBe(500)
  expect(pause(3, 1)).toBe(4000)
  expect(pause(20, 1)).toBe(8000)
  expect(pause(20, 0)).toBe(4000)
})

test('comes back after losing the line, and stops when told to', () => {
  vi.useFakeTimers()
  const sockets: { onopen?: () => void; onclose?: (e: { code: number }) => void; onmessage?: (e: { data: string }) => void; close: () => void }[] = []
  vi.stubGlobal('WebSocket', class {
    static CONNECTING = 0
    static OPEN = 1
    readyState = 0
    close = vi.fn()
    constructor() {
      sockets.push(this)
    }
  })
  const heard = vi.fn()
  const stop = connect(heard)
  sockets[0]!.onopen!()
  expect(heard).not.toHaveBeenCalled()
  sockets[0]!.onmessage!({ data: '{"kind":"connected","username":""}' })
  sockets[0]!.onmessage!({ data: '{"kind":"changed","username":"momo"}' })
  expect(heard.mock.calls).toEqual([[{ kind: 'connected', username: '' }], [{ kind: 'changed', username: 'momo' }]])
  sockets[0]!.onclose!({ code: 1006 })
  vi.advanceTimersByTime(600)
  expect(sockets).toHaveLength(2)
  // Stopped while still connecting: it closes once it can.
  stop()
  expect(sockets[1]!.close).not.toHaveBeenCalled()
  sockets[1]!.onopen!()
  expect(sockets[1]!.close).toHaveBeenCalled()
  expect(heard).toHaveBeenCalledTimes(2)
  sockets[1]!.onclose!({ code: 1006 })
  vi.advanceTimersByTime(60_000)
  expect(sockets).toHaveLength(2)
  vi.useRealTimers()
})

test('asks who is signed in when the server says nobody is', () => {
  vi.useFakeTimers()
  const sockets: { onclose?: (e: { code: number }) => void; close: () => void }[] = []
  vi.stubGlobal('WebSocket', class {
    static CONNECTING = 0
    readyState = 3
    close = vi.fn()
    constructor() {
      sockets.push(this)
    }
  })
  const asked = vi.fn()
  window.addEventListener(SESSION_CHANGED, asked)
  const stop = connect(vi.fn())
  sockets[0]!.onclose!({ code: 1006 })
  expect(asked).not.toHaveBeenCalled()
  vi.advanceTimersByTime(600)
  sockets[1]!.onclose!({ code: 4401 })
  expect(asked).toHaveBeenCalledTimes(1)
  stop()
  // A line that was already given up says nothing.
  sockets[1]!.onclose!({ code: 4401 })
  expect(asked).toHaveBeenCalledTimes(1)
  window.removeEventListener(SESSION_CHANGED, asked)
  vi.useRealTimers()
})
