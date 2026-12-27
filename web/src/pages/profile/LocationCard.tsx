import { useState } from 'react'
import { removeLocation, searchPlaces, setPlace, setPosition } from '../../api/profile'
import { Button } from '../../components/Button'
import { Card } from '../../components/Card'
import { Field } from '../../components/Field'
import { Notice } from '../../components/Notice'
import { useAction } from '../../forms/useAction'
import { useSuggestions } from '../../forms/useSuggestions'
import type { CardProps } from './ProfilePage'

const askDevice = () =>
  new Promise<GeolocationPosition>((resolve, reject) => {
    navigator.geolocation.getCurrentPosition(resolve, reject, { timeout: 15_000, maximumAge: 300_000 })
  })

export function LocationCard({ profile, onChange }: CardProps) {
  const [text, setText] = useState('')
  const { busy, problem, run, setProblem } = useAction()
  const places = useSuggestions(text, searchPlaces)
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
            ? 'Your browser didn’t share your position. That’s fine: search for your city or neighbourhood instead.'
            : 'We couldn’t find your position. Try again, or search for your city or neighbourhood.',
        )
        return
      }
      onChange(await setPosition(position.coords.latitude, position.coords.longitude))
    })

  return (
    <Card>
      <h2 className="text-2xl">Where you are</h2>
      <p className="text-rice-dim">
        We use this to find people nearby. Others see the name of the area and how far away you are, never your exact
        position.
      </p>
      {location && (
        <p>
          <strong className="text-matcha">{location.place.label}</strong>
          <span className="block text-sm text-rice-dim">
            {location.gps ? 'From your device, rounded to about 100 metres.' : 'Chosen by you.'}
          </span>
        </p>
      )}
      {problem && <Notice kind="problem">{problem}</Notice>}

      <div className="flex flex-col gap-2">
        <Field
          label={location ? 'Choose another city or neighbourhood' : 'City or neighbourhood'}
          type="search"
          value={text}
          maxLength={80}
          autoComplete="off"
          onChange={(event) => setText(event.target.value)}
        />
        {places.length > 0 && (
          <ul aria-label="Matching places" className="flex flex-col gap-1">
            {places.map((place) => (
              <li key={place.id}>
                <button
                  type="button"
                  disabled={busy}
                  onClick={() =>
                    void run(async () => {
                      onChange(await setPlace(place.id))
                      setText('')
                    })
                  }
                  className="min-h-11 w-full cursor-pointer rounded-xl bg-night-high px-4 py-2 text-left hover:text-matcha"
                >
                  {place.label}
                </button>
              </li>
            ))}
          </ul>
        )}
      </div>

      <div className="flex flex-col gap-3 border-t-2 border-night-high pt-5">
        <p className="text-sm text-rice-dim">
          Or let your device tell us. By pressing the button you agree that we store your position, rounded to about 100
          metres. Choose a place by hand or remove your location at any time to withdraw.
        </p>
        <div className="flex flex-wrap gap-3">
          {/* Browsers only offer this over HTTPS or on this computer. */}
          {window.isSecureContext && 'geolocation' in navigator && (
            <Button look="quiet" busy={busy} onClick={() => void locate()}>
              {busy ? 'One moment…' : 'Use my position'}
            </Button>
          )}
          {location && (
            <Button look="danger" busy={busy} onClick={() => void run(async () => onChange(await removeLocation()))}>
              Remove my location
            </Button>
          )}
        </div>
      </div>
    </Card>
  )
}
