import { useEffect, useState } from 'react'

/** Looks something up while the person types, a moment after they pause. */
export function useSuggestions<T>(text: string, search: (text: string, signal: AbortSignal) => Promise<T[]>): T[] {
  const [found, setFound] = useState<{ text: string; items: T[] }>({ text: '', items: [] })
  useEffect(() => {
    if (!text.trim()) return
    const request = new AbortController()
    const timer = setTimeout(() => {
      // Suggestions are only a help: without them, typing still works.
      search(text, request.signal).then((items) => setFound({ text, items }), () => {})
    }, 200)
    return () => {
      clearTimeout(timer)
      request.abort()
    }
  }, [text, search])
  return text.trim() ? found.items : []
}
