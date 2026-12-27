import { useEffect, useState } from 'react'
import { api, ApiError } from '../api/client'

/** A placeholder that proves browser, server and database are connected. */
export function Home() {
  const [status, setStatus] = useState('Looking for the server…')

  useEffect(() => {
    const request = new AbortController()
    api('/health', { signal: request.signal }).then(
      () => setStatus('Everything is connected.'),
      (error: unknown) => {
        if (request.signal.aborted) return
        setStatus(error instanceof ApiError ? error.message : 'Something went wrong. Please try again.')
      },
    )
    return () => request.abort()
  }, [])

  return (
    <>
      <h1 className="text-4xl font-bold">Two mochi, one heart</h1>
      <p role="status" className="text-rice-dim">
        {status}
      </p>
    </>
  )
}
