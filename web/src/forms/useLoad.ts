import { useCallback, useEffect, useState } from 'react'
import { ApiError } from '../api/client'
import { t } from '../i18n/t'

/**
 * Loads something for a page. `load` must keep its identity between renders.
 * `reload` asks again quietly and keeps showing the old answer meanwhile.
 */
export function useLoad<T>(load: (signal: AbortSignal) => Promise<T>) {
  const [state, setState] = useState<{ data?: T; error?: ApiError; by?: unknown }>({})
  const [round, setRound] = useState(0)
  useEffect(() => {
    const request = new AbortController()
    load(request.signal).then(
      (data) => setState({ data, by: load }),
      (reason: unknown) => {
        if (request.signal.aborted) return
        const error = reason instanceof ApiError ? reason : new ApiError(0, 'unexpected', t('Something went wrong. Please try again.'))
        setState({ error, by: load })
      },
    )
    return () => request.abort()
  }, [load, round])
  const reload = useCallback(() => setRound((n) => n + 1), [])
  // An answer to another question doesn't belong on this page.
  return state.by === load ? { data: state.data, error: state.error, reload } : { data: undefined, error: undefined, reload }
}
