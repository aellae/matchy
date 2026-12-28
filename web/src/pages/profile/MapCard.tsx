import { showOnMap } from '../../api/profile'
import { Button } from '../../components/Button'
import { Card } from '../../components/Card'
import { Notice } from '../../components/Notice'
import { TextLink } from '../../components/TextLink'
import { useAction } from '../../forms/useAction'
import type { CardProps } from './ProfilePage'
import { useHashFocus } from './useHashFocus'
import { rich, t } from '../../i18n/t'

/** The choice to be on the map. It is separate from sharing a position. */
export function MapCard({ profile, onChange }: CardProps) {
  const { busy, problem, run } = useAction()
  const title = useHashFocus('map')
  const { onMap, location } = profile
  return (
    <Card>
      <h2 ref={title} tabIndex={-1} className="self-start text-2xl">
        {t('The map')}
      </h2>
      <p className="text-rice-dim">
        {rich('If you want, people who fit can also find you on a {map}. It shows you at a random point up to 3 km from the middle of your area. That point doesn’t depend on where you really are. You can leave the map at any time.', {
          map: <TextLink to="/map">{t('map')}</TextLink>,
        })}
      </p>
      <p className="font-bold">{onMap ? `✓ ${t('You are on the map.')}` : t('You are not on the map.')}</p>
      {problem && <Notice kind="problem">{problem}</Notice>}
      {location || onMap ? (
        <Button
          look={onMap ? 'danger' : 'quiet'}
          busy={busy}
          className="self-start"
          onClick={() => void run(async () => onChange(await showOnMap(!onMap)))}
        >
          {onMap ? t('Leave the map') : t('Show me on the map')}
        </Button>
      ) : (
        <p className="text-sm text-rice-dim">{t('Tell us where you are first.')}</p>
      )}
    </Card>
  )
}
