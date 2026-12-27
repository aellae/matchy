import { act, render, screen } from '@testing-library/react'
import { expect, test, vi } from 'vitest'
import { SESSION_CHANGED } from '../api/client'
import { useSession } from './session'
import { SessionProvider } from './SessionProvider'

const Who = () => {
  const { user } = useSession()
  return <p>{user === undefined ? 'asking' : (user?.username ?? 'nobody')}</p>
}
const session = (username: string | null) =>
  new Response(JSON.stringify({ user: username && { username, firstName: 'x' }, csrfToken: 'x' }))

test('follows a change of account from another tab', async () => {
  const fetch = vi.fn(async () => session('momo'))
  vi.stubGlobal('fetch', fetch)
  render(<SessionProvider><Who /></SessionProvider>)
  expect(screen.getByText('asking')).toBeInTheDocument()
  expect(await screen.findByText('momo')).toBeInTheDocument()
  fetch.mockImplementation(async () => session(null))
  act(() => void window.dispatchEvent(new Event(SESSION_CHANGED)))
  expect(await screen.findByText('nobody')).toBeInTheDocument()
})

test('counts as signed out when the server is unreachable', async () => {
  vi.stubGlobal('fetch', vi.fn(async () => { throw new TypeError('offline') }))
  render(<SessionProvider><Who /></SessionProvider>)
  expect(await screen.findByText('nobody')).toBeInTheDocument()
})
