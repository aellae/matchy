import { useState } from 'react'
import { Navigate, Outlet, useLocation, type RouteObject } from 'react-router'
import { Layout } from './components/Layout'
import { Loading } from './mochi/Mochi'
import { Forgotten, Resend } from './pages/accounts/AskForEmail'
import { Confirm, ConfirmNewEmail, Reset } from './pages/accounts/links'
import { Register } from './pages/accounts/Register'
import { SignIn } from './pages/accounts/SignIn'
import { Welcome } from './pages/accounts/Welcome'
import { Home } from './pages/Home'
import { Crashed, NotFound } from './pages/Problem'
import { PeoplePage } from './pages/people/PeoplePage'
import { ActivityPage } from './pages/activity/ActivityPage'
import { NotificationsPage } from './pages/activity/NotificationsPage'
import { ChatPage } from './pages/chat/ChatPage'
import { MapPage } from './pages/map/MapPage'
import { DatesPage } from './pages/dates/DatesPage'
import { PersonPage } from './pages/people/PersonPage'
import { ProfilePage } from './pages/profile/ProfilePage'
import { useSession } from './session/session'

const Page = () => (
  <Layout>
    <Outlet />
  </Layout>
)

/**
 * Pages that make no sense once you are signed in. Signing in leads to the page
 * that asked for it, or home. That page travels in the browser's history and not
 * in the address, so nobody can send a link that leads somewhere else.
 */
function ForVisitors() {
  const { user } = useSession()
  const { state } = useLocation() as { state: { next?: string } | null }
  if (user === undefined) return <Loading />
  return user ? <Navigate to={state?.next ?? '/'} replace /> : <Outlet />
}

function ForMembers() {
  const { user } = useSession()
  const { pathname, search, hash } = useLocation()
  const [entered, setEntered] = useState(false)
  if (user && !entered) setEntered(true)
  if (user === undefined) return <Loading />
  if (user) return <Outlet />
  // Whoever signed out here doesn't leave their last page to the next person.
  return <Navigate to="/sign-in" replace state={entered ? null : { next: pathname + search + hash }} />
}

export const routes: RouteObject[] = [
  {
    errorElement: <Crashed />,
    children: [
      {
        element: <Page />,
        children: [
          { path: '/', element: <Home /> },
          { path: '/confirm', element: <Confirm /> },
          { path: '/confirm-email', element: <ConfirmNewEmail /> },
          { path: '/reset', element: <Reset /> },
          {
            element: <ForMembers />,
            children: [
              { path: '/profile', element: <ProfilePage /> },
              { path: '/people/:username', element: <PersonPage /> },
              { path: '/map', element: <MapPage /> },
              { path: '/dates', element: <DatesPage /> },
              { path: '/activity', element: <ActivityPage /> },
              { path: '/news', element: <NotificationsPage /> },
              { path: '/chat/:username?', element: <ChatPage /> },
              // The keys keep one list from showing for a moment as the other.
              { path: '/browse', element: <PeoplePage key="suggestions" list="suggestions" /> },
              { path: '/search', element: <PeoplePage key="search" list="search" /> },
            ],
          },
          {
            element: <ForVisitors />,
            children: [
              { path: '/welcome', element: <Welcome /> },
              { path: '/join', element: <Register /> },
              { path: '/sign-in', element: <SignIn /> },
              { path: '/forgotten', element: <Forgotten /> },
              { path: '/resend', element: <Resend /> },
            ],
          },
        ],
      },
    ],
  },
  // Left out of the finished build: Vite replaces DEV with false.
  ...(import.meta.env.DEV
    ? [{ path: '/design', lazy: async () => ({ Component: (await import('./pages/Design')).default }) }]
    : []),
  { path: '*', element: <NotFound /> },
]
