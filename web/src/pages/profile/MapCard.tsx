import { useEffect, useRef } from 'react'
import { useLocation } from 'react-router'
import { showOnMap } from '../../api/profile'
import { Button } from '../../components/Button'
import { Card } from '../../components/Card'
import { Notice } from '../../components/Notice'
import { TextLink } from '../../components/TextLink'
import { useAction } from '../../forms/useAction'
import type { CardProps } from './ProfilePage'

/** The choice to be on the map. It is separate from sharing a position. */
export function MapCard({ profile, onChange }: CardProps) {
  const { busy, problem, run } = useAction()
  const title = useRef<HTMLHeadingElement>(null)
  const { hash } = useLocation()
  useEffect(() => {
    if (hash === '#map') title.current?.focus()
  }, [hash])
  const { onMap, location } = profile
  return (
    <Card>
      <h2 ref={title} tabIndex={-1} className="self-start text-2xl">
        The map
      </h2>
      <p className="text-rice-dim">
        If you want, people who fit can also find you on a <TextLink to="/map">map</TextLink>. It shows you at a random
        point up to 3 km from the middle of your area. That point doesn’t depend on where you really are. You can leave the
        map at any time.
      </p>
      <p className="font-bold">{onMap ? '✓ You are on the map.' : 'You are not on the map.'}</p>
      {problem && <Notice kind="problem">{problem}</Notice>}
      {location || onMap ? (
        <Button
          look={onMap ? 'danger' : 'quiet'}
          busy={busy}
          className="self-start"
          onClick={() => void run(async () => onChange(await showOnMap(!onMap)))}
        >
          {onMap ? 'Leave the map' : 'Show me on the map'}
        </Button>
      ) : (
        <p className="text-sm text-rice-dim">Tell us where you are first.</p>
      )}
    </Card>
  )
}
