import { expect, test, vi } from 'vitest'
import { api, ApiError, SESSION_CHANGED, setCsrfToken } from './client'

const answer = (status: number, body: string | null) =>
  vi.stubGlobal('fetch', vi.fn(async () => new Response(body, { status })))

test('returns the decoded answer', async () => {
  answer(200, '{"status":"ok"}')
  expect(await api('/health')).toEqual({ status: 'ok' })
})

test('accepts an empty answer', async () => {
  answer(204, null)
  expect(await api('/session', { method: 'DELETE' })).toBeUndefined()
})

test('sends a body as JSON', async () => {
  answer(200, '{}')
  await api('/x', { method: 'POST', body: { a: 1 } })
  expect(fetch).toHaveBeenCalledWith(
    '/api/x',
    expect.objectContaining({ method: 'POST', body: '{"a":1}', headers: { 'Content-Type': 'application/json' } }),
  )
})

test('sends a file as it is', async () => {
  answer(200, '{}')
  const body = new Blob(['x'], { type: 'image/png' })
  await api('/x', { method: 'POST', body })
  expect(fetch).toHaveBeenCalledWith('/api/x', expect.objectContaining({ body, headers: {} }))
})

test('keeps the message and the fields of an error', async () => {
  answer(422, '{"error":{"code":"invalid","message":"Look again.","fields":{"email":"Missing."}}}')
  const error = await api('/x').catch((e: unknown) => e)
  expect(error).toBeInstanceOf(ApiError)
  expect(error).toMatchObject({ status: 422, code: 'invalid', message: 'Look again.', fields: { email: 'Missing.' } })
})

test.each([
  ['a page from a proxy', 502, '<h1>Bad gateway</h1>'],
  ['an unexpected shape', 500, 'null'],
])('gives a readable message for %s', async (_, status, body) => {
  answer(status, body)
  await expect(api('/x')).rejects.toMatchObject({ status, message: 'Something went wrong. Please try again.' })
})

test('explains a lost connection', async () => {
  vi.stubGlobal('fetch', vi.fn(async () => { throw new TypeError('Failed to fetch') }))
  await expect(api('/x')).rejects.toMatchObject({ status: 0, code: 'offline' })
})

test('a cancelled request stays cancelled', async () => {
  const reason = new DOMException('stop', 'AbortError')
  vi.stubGlobal('fetch', vi.fn(async () => { throw reason }))
  await expect(api('/x', { signal: AbortSignal.abort() })).rejects.toBe(reason)
})

test('sends the CSRF token with changes only', async () => {
  answer(200, '{}')
  setCsrfToken('abc')
  await api('/x')
  await api('/x', { method: 'DELETE' })
  setCsrfToken('')
  const headers = vi.mocked(fetch).mock.calls.map(([, init]) => init?.headers)
  expect(headers).toEqual([{}, { 'X-CSRF-Token': 'abc' }])
})

test.each([
  ['a lost session', '/profile', 'unauthenticated', 1],
  ['another account in this browser', '/session', 'stale_session', 1],
  ['a wrong password', '/session', 'unauthenticated', 0],
])('%s announces the change %#', async (_, path, code, times) => {
  answer(401, JSON.stringify({ error: { code, message: 'No.' } }))
  const heard = vi.fn()
  window.addEventListener(SESSION_CHANGED, heard)
  await api(path, { method: 'POST' }).catch(() => {})
  window.removeEventListener(SESSION_CHANGED, heard)
  expect(heard).toHaveBeenCalledTimes(times)
})
