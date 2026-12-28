import { useCallback } from 'react'
import { useSearchParams } from 'react-router'
import { isPassing } from '../../api/live'
import { getEncounters, type EncounterList } from '../../api/people'
import { Button } from '../../components/Button'
import { Retry } from '../../components/Retry'
import { when } from '../../components/when'
import { useLoad } from '../../forms/useLoad'
import { useLiveEvents } from '../../live/live'
import { Loading, Mochi } from '../../mochi/Mochi'
import { PersonCard } from '../people/PersonCard'
import { t } from '../../i18n/t'

const lists: { list: Exclude<EncounterList, 'you-blocked'>; label: string; empty: string }[] = [
  { list: 'squished-you', label: t('Squished you'), empty: t('Nobody squished you yet. Squishing others is a good start.') },
  { list: 'visited-you', label: t('Viewed you'), empty: t('Nobody looked at your profile yet.') },
  { list: 'you-squished', label: t('You squished'), empty: t('You haven’t squished anyone yet.') },
  { list: 'you-visited', label: t('You viewed'), empty: t('You haven’t looked at anyone yet.') },
]

const notes: Record<Exclude<EncounterList, 'you-blocked'>, (when: string) => string> = {
  'squished-you': (when) => t('Squished you {when}', { when }),
  'visited-you': (when) => t('Viewed you {when}', { when }),
  'you-squished': (when) => t('Squished {when}', { when }),
  'you-visited': (when) => t('Viewed {when}', { when }),
}

/** Who looked at you and squished you, and the other way round. */
export function ActivityPage() {
  const [query, setQuery] = useSearchParams()
  const current = lists.find(({ list }) => list === query.get('list')) ?? lists[0]!
  const { list } = current
  const { data: people, error, reload } = useLoad(useCallback((signal: AbortSignal) => getEncounters(list, signal), [list]))
  useLiveEvents((event) => {
    if (!isPassing(event)) reload()
  })

  return (
    <div className="flex flex-1 flex-col gap-6">
      <h1 className="text-4xl">{t('Activity')}</h1>
      <div className="flex flex-wrap gap-2">
        {lists.map((one) => (
          <Button
            key={one.list}
            size="small"
            look={one.list === list ? 'main' : 'quiet'}
            aria-pressed={one.list === list}
            onClick={() => setQuery({ list: one.list }, { replace: true })}
          >
            {one.label}
          </Button>
        ))}
      </div>
      {error && <Retry error={error} onRetry={reload} />}
      {!people && !error && <Loading />}
      {people?.length === 0 && (
        <div className="flex flex-col items-center gap-3 text-center">
          <Mochi who="them" pose="peek" className="size-32" />
          <p>{current.empty}</p>
        </div>
      )}
      <ul className="grid grid-cols-2 gap-3 sm:gap-5 md:grid-cols-3 lg:grid-cols-4">
        {people?.map((person) => (
          <li key={person.username}>
            <PersonCard person={person} note={notes[list](when(person.at))} />
          </li>
        ))}
      </ul>
    </div>
  )
}
