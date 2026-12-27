import { render, screen } from '@testing-library/react'
import { createMemoryRouter, RouterProvider, type RouteObject } from 'react-router'
import { expect, test, vi } from 'vitest'
import { routes } from './routes'

const open = (path: string) =>
  render(<RouterProvider router={createMemoryRouter(routes, { initialEntries: [path] })} />)

const expectFrame = () => {
  for (const role of ['banner', 'main', 'contentinfo']) expect(screen.getByRole(role)).toBeInTheDocument()
}

test('the home page reports a working server', async () => {
  vi.stubGlobal('fetch', vi.fn(async () => new Response('{"status":"ok"}')))
  open('/')
  expect(await screen.findByText('Everything is connected.')).toBeInTheDocument()
  expectFrame()
})

test('the home page shows why the server is unavailable', async () => {
  vi.stubGlobal('fetch', vi.fn(async () => new Response('{"error":{"code":"unavailable","message":"Napping."}}', { status: 503 })))
  open('/')
  expect(await screen.findByText('Napping.')).toBeInTheDocument()
})

test('an unknown address gets a page of its own', () => {
  open('/no/such/page')
  expect(screen.getByRole('heading', { name: 'There is nothing here' })).toBeInTheDocument()
  expectFrame()
})

test('a crash shows a page instead of an empty screen', () => {
  vi.spyOn(console, 'error').mockImplementation(() => {})
  const Broken = () => { throw new Error('boom') }
  const broken = [{ ...routes[0], children: [{ path: '/', element: <Broken /> }] } as RouteObject]
  render(<RouterProvider router={createMemoryRouter(broken, { initialEntries: ['/'] })} />)
  expect(screen.getByRole('heading', { name: 'Something went wrong' })).toBeInTheDocument()
  expect(screen.queryByText('boom')).not.toBeInTheDocument()
  expectFrame()
})
