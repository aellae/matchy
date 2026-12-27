import { useRef, useState } from 'react'
import { ApiError } from '../api/client'

/** Runs one action at a time for buttons outside a form, and keeps its problem. */
export function useAction() {
  const [busy, setBusy] = useState(false)
  const [problem, setProblem] = useState('')
  const running = useRef(false)

  const run = async (action: () => Promise<void>) => {
    if (running.current) return
    running.current = true
    setBusy(true)
    setProblem('')
    try {
      await action()
    } catch (error) {
      setProblem(error instanceof ApiError ? error.message : 'Something went wrong. Please try again.')
    } finally {
      running.current = false
      setBusy(false)
    }
  }
  return { busy, problem, run, setProblem }
}
