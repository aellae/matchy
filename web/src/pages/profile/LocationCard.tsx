import { removeLocation, setPlace, setPosition } from '../../api/profile'
import { Button } from '../../components/Button'
import { Card } from '../../components/Card'
import { Notice } from '../../components/Notice'
import { PlaceSearch } from '../../components/PlaceSearch'
import { useAction } from '../../forms/useAction'
import type { CardProps } from './ProfilePage'
import { t } from '../../i18n/t'

const askDevice = () =>
  new Promise<GeolocationPosition>((resolve, reject) => {
    navigator.geolocation.getCurrentPosition(resolve, reject, { timeout: 15_000, maximumAge: 300_000 })
  })

export function LocationCard({ profile, onChange }: CardProps) {
  const { busy, problem, run, setProblem } = useAction()
  const { location } = profile

  const locate = () =>
    run(async () => {
      let position: GeolocationPosition
      try {
        position = await askDevice()
      } catch (error) {
        const denied = (error as GeolocationPositionError).code === 1
        setProblem(
          denied
            ? t('Your browser didn’t share your position. That’s fine: search for your city or neighbourhood instead.')
            : t('We couldn’t find your position. Try again, or search for your city or neighbourhood.'),
        )
        return
      }
      onChange(await setPosition(position.coords.latitude, position.coords.longitude))
    })

  return (
    <Card>
      <h2 className="text-2xl">{t('Where you are')}</h2>
      <p className="text-ink-dim">
        {t('We use this to find people nearby. Others see the name of the area and how far away you are, never your exact position.')}
      </p>
      {location && (
        <p>
          <strong className="text-matcha-deep">{location.place.label}</strong>
          <span className="block text-sm text-ink-dim">
            {location.gps ? t('From your device, rounded to about 100 metres.') : t('Chosen by you.')}
          </span>
        </p>
      )}
      {problem && <Notice kind="problem">{problem}</Notice>}

      <PlaceSearch
        label={location ? t('Choose another city or neighbourhood') : t('City or neighbourhood')}
        disabled={busy}
        onChoose={(place) => void run(async () => onChange(await setPlace(place.id)))}
      />

      <div className="flex flex-col gap-3 border-t-2 border-cream-high pt-5">
        <p className="text-sm text-ink-dim">
          {t('Or let your device tell us. By pressing the button you agree that we store your position, rounded to about 100 metres. Choose a place by hand or remove your location at any time to withdraw.')}
        </p>
        <div className="flex flex-wrap gap-3">
          {/* Browsers only offer this over HTTPS or on this computer. */}
          {window.isSecureContext && 'geolocation' in navigator && (
            <Button look="quiet" busy={busy} onClick={() => void locate()}>
              {busy ? t('One moment…') : t('Use my position')}
            </Button>
          )}
          {location && (
            <Button look="danger" busy={busy} onClick={() => void run(async () => onChange(await removeLocation()))}>
              {t('Remove my location')}
            </Button>
          )}
        </div>
      </div>
    </Card>
  )
}
