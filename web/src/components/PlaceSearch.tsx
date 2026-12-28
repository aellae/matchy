import { useState } from 'react'
import { searchPlaces, type Place } from '../api/profile'
import { useSuggestions } from '../forms/useSuggestions'
import { Field } from './Field'
import { t } from '../i18n/t'

type Props = { label: string; disabled?: boolean; error?: string; onChoose: (place: Place) => void }

/** Finds a city or neighbourhood by name. */
export function PlaceSearch({ label, disabled, error, onChoose }: Props) {
  const [text, setText] = useState('')
  const places = useSuggestions(text, searchPlaces)
  return (
    <div className="flex flex-col gap-2">
      <Field
        label={label}
        type="search"
        value={text}
        maxLength={80}
        autoComplete="off"
        error={error}
        onChange={(event) => setText(event.target.value)}
      />
      {places.length > 0 && (
        <ul aria-label={t('Matching places')} className="flex flex-col gap-1">
          {places.map((place) => (
            <li key={place.id}>
              <button
                type="button"
                disabled={disabled}
                onClick={() => {
                  setText('')
                  onChoose(place)
                }}
                className="min-h-11 w-full cursor-pointer rounded-xl bg-cream-high px-4 py-2 text-left hover:text-matcha-deep"
              >
                {place.label}
              </button>
            </li>
          ))}
        </ul>
      )}
    </div>
  )
}
