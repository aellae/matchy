import { useEffect, useRef, useSyncExternalStore } from 'react'
import heart from './assets/heart.png'
import story from './assets/story.png'

const query = '(prefers-reduced-motion: reduce)'
const subscribe = (onChange: () => void) => {
  const media = window.matchMedia(query)
  media.addEventListener('change', onChange)
  return () => media.removeEventListener('change', onChange)
}

type Props = {
  /** Forwards for a new match, backwards when one ends. */
  direction: 'forwards' | 'backwards'
  /** Called once: when the last frame is reached, or at once without movement. */
  onEnd?: () => void
}

/** The whole painted animation, played once. Say what happened in words nearby. */
export function Story({ direction, onEnd }: Props) {
  const still = useSyncExternalStore(subscribe, () => window.matchMedia(query).matches)
  const latest = useRef(onEnd)
  useEffect(() => {
    latest.current = onEnd
  })
  useEffect(() => {
    if (still) latest.current?.()
  }, [still])

  if (still) return <img src={heart} alt="" width={320} height={320} className="mx-auto size-40" />
  return (
    <div className={direction === 'backwards' ? 'story story-backwards' : 'story'}>
      <img src={story} alt="" onAnimationEnd={() => latest.current?.()} />
    </div>
  )
}
