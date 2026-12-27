import type { RouteObject } from 'react-router'
import { Outlet } from 'react-router'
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
  { path: '*', element: <NotFound /> },
]
