import { useEffect, useRef } from 'react'
import { useLocation } from 'react-router'

/** Moves to a title when the address ends with #name. The page loads first, so the browser can't do it. */
export function useHashFocus(name: string) {
  const title = useRef<HTMLHeadingElement>(null)
  const { hash } = useLocation()
  useEffect(() => {
    if (hash === `#${name}`) title.current?.focus()
  }, [hash, name])
  return title
}
