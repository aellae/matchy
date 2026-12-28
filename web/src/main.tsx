import { StrictMode } from 'react'
import { createRoot } from 'react-dom/client'
import { createBrowserRouter } from 'react-router'
import { RouterProvider } from 'react-router/dom'
import { CallProvider } from './calls/CallProvider'
import { LiveProvider } from './live/LiveProvider'
import { routes } from './routes'
import { SessionProvider } from './session/SessionProvider'
import './styles/index.css'

createRoot(document.getElementById('root')!).render(
  <StrictMode>
    <SessionProvider>
      <LiveProvider>
        <CallProvider>
          <RouterProvider router={createBrowserRouter(routes)} />
        </CallProvider>
      </LiveProvider>
    </SessionProvider>
  </StrictMode>,
)
