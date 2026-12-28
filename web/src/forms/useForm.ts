import { useRef, useState, type FormEvent } from 'react'
import { ApiError } from '../api/client'
import { t } from '../i18n/t'

const unexpected = new ApiError(0, 'unexpected', t('Something went wrong. Please try again.'))

/**
 * Runs an action when a form is sent. While it runs the form is busy; if it
 * fails, `error` holds the reason and the first field with a problem gets focus.
 */
export function useForm(action: (values: Record<string, string>, data: FormData) => Promise<void>) {
  const [busy, setBusy] = useState(false)
  const [error, setError] = useState<ApiError | null>(null)
  const running = useRef(false)

  const onSubmit = async (event: FormEvent<HTMLFormElement>) => {
    event.preventDefault()
    // State arrives a moment later than a quick second click.
    if (running.current) return
    running.current = true
    const form = event.currentTarget
    const values: Record<string, string> = {}
    const data = new FormData(form)
    for (const [name, value] of data) if (typeof value === 'string') values[name] = value
    setBusy(true)
    setError(null)
    try {
      await action(values, data)
    } catch (reason) {
      const problem = reason instanceof ApiError ? reason : unexpected
      setError(problem)
      const first = [...form.elements].find((e) => (e instanceof HTMLInputElement || e instanceof HTMLTextAreaElement) && e.name in problem.fields)
      if (first instanceof HTMLElement) first.focus()
    } finally {
      running.current = false
      setBusy(false)
    }
  }
  return { busy, error, fields: error?.fields ?? {}, onSubmit }
}
