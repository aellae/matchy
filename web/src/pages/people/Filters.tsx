import { useState, type FormEvent } from 'react'
import type { Place } from '../../api/profile'
import { Button } from '../../components/Button'
import { Field } from '../../components/Field'
import { PlaceSearch } from '../../components/PlaceSearch'
import { TagInput } from '../profile/TagInput'
import { t } from '../../i18n/t'

const limits = [
  { name: 'minAge', label: t('Youngest age'), min: 18, max: 120 },
  { name: 'maxAge', label: t('Oldest age'), min: 18, max: 120 },
  { name: 'minFame', label: t('Lowest fame'), min: 0, max: 100 },
  { name: 'maxFame', label: t('Highest fame'), min: 0, max: 100 },
  { name: 'maxKm', label: t('Distance, in km'), min: 1, max: 20000 },
  { name: 'minCommon', label: t('Tags in common'), min: 0, max: 10 },
]

type Props = {
  query: URLSearchParams
  /** The saved limits. Emptying one of these has to be said, or it would come back. */
  saved?: Record<string, unknown>
  /** The place searched from. Only the search has one. */
  near?: Place | null
  withPlace: boolean
  problems: Record<string, string>
  onApply: (query: URLSearchParams) => void
}

/** All the limits for a list. They live in the address, so going back keeps them. */
export function Filters({ query, saved = {}, near = null, withPlace, problems, onApply }: Props) {
  const [tags, setTags] = useState(query.getAll('tag'))
  const [place, setPlace] = useState<Place | null>(near)

  const apply = (event: FormEvent<HTMLFormElement>) => {
    event.preventDefault()
    const data = new FormData(event.currentTarget)
    const next = new URLSearchParams()
    for (const name of ['sort', 'reverse']) if (query.has(name)) next.set(name, query.get(name)!)
    for (const { name } of limits) if (data.get(name) || name in saved) next.set(name, String(data.get(name) ?? ''))
    const unconfirmed = String(data.get('newTag') ?? '').trim()
    for (const tag of new Set(unconfirmed ? [...tags, unconfirmed.replace(/^#/, '').toLowerCase()] : tags)) next.append('tag', tag)
    if (place) next.set('near', String(place.id))
    onApply(next)
  }

  return (
    <form onSubmit={apply} className="flex flex-col gap-5 rounded-3xl bg-night-raised p-5">
      <div className="grid grid-cols-2 items-end gap-4 md:grid-cols-3">
        {limits.map(({ name, label, min, max }) => (
          <Field
            key={name}
            label={label}
            name={name}
            type="number"
            inputMode="numeric"
            min={min}
            max={max}
            defaultValue={query.get(name) ?? ''}
            error={problems[name]}
          />
        ))}
      </div>
      {withPlace && (
        <div className="flex flex-col gap-2">
          <PlaceSearch label={t('Near a city or neighbourhood')} error={problems.near} onChoose={setPlace} />
          {place && (
            <p className="flex flex-wrap items-center gap-3">
              <strong className="text-matcha">{place.label}</strong>
              <Button look="quiet" size="small" onClick={() => setPlace(null)}>
                {t('Use my own location')}
              </Button>
            </p>
          )}
        </div>
      )}
      <TagInput
        label={t('They like all of these')}
        hint={t('Such as #vegan or #geek. Press Enter after each one.')}
        tags={tags}
        onChange={setTags}
        error={problems.tags}
      />
      <div className="flex flex-wrap gap-3">
        <Button type="submit" size="small">
          {withPlace ? t('Search') : t('Apply filters')}
        </Button>
        <Button look="quiet" size="small" onClick={() => onApply(new URLSearchParams())}>
          {Object.keys(saved).length > 0 ? t('Back to my preferences') : t('Clear')}
        </Button>
      </div>
    </form>
  )
}
