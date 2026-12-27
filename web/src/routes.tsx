import { Outlet, type RouteObject } from 'react-router'
import { Layout } from './components/Layout'
import { Home } from './pages/Home'
import { Crashed, NotFound } from './pages/Problem'

const Page = () => (
  <Layout>
    <Outlet />
  </Layout>
)

export const routes: RouteObject[] = [
  { errorElement: <Crashed />, children: [{ element: <Page />, children: [{ path: '/', element: <Home /> }] }] },
  // Left out of the finished build: Vite replaces DEV with false.
  ...(import.meta.env.DEV
    ? [{ path: '/design', lazy: async () => ({ Component: (await import('./pages/Design')).default }) }]
    : []),
  { path: '*', element: <NotFound /> },
]
