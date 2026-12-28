import { useCallback } from 'react'
import { useSearchParams } from 'react-router'
import { getEncounters, type EncounterList } from '../../api/people'
import { Button } from '../../components/Button'
import { Retry } from '../../components/Retry'
import { when } from '../../components/when'
import { useLoad } from '../../forms/useLoad'
import { useLiveEvents } from '../../live/live'
import { Loading, Mochi } from '../../mochi/Mochi'
import { PersonCard } from '../people/PersonCard'

const lists: { list: EncounterList; label: string; verb: string; empty: string }[] = [
  { list: 'squished-you', label: 'Squished you', verb: 'Squished you', empty: 'Nobody squished you yet. Squishing others is a good start.' },
  { list: 'visited-you', label: 'Viewed you', verb: 'Viewed you', empty: 'Nobody looked at your profile yet.' },
  { list: 'you-squished', label: 'You squished', verb: 'Squished', empty: 'You haven’t squished anyone yet.' },
  { list: 'you-visited', label: 'You viewed', verb: 'Viewed', empty: 'You haven’t looked at anyone yet.' },
]

/** Who looked at you and squished you, and the other way round. */
export function ActivityPage() {
  const [query, setQuery] = useSearchParams()
  const current = lists.find(({ list }) => list === query.get('list')) ?? lists[0]!
  const { list } = current
  const { data: people, error, reload } = useLoad(useCallback((signal: AbortSignal) => getEncounters(list, signal), [list]))
  useLiveEvents(reload)

  return (
    <div className="flex flex-1 flex-col gap-6">
      <h1 className="text-4xl">Activity</h1>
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
            <PersonCard person={person} note={`${current.verb} ${when(person.at)}`} />
          </li>
        ))}
      </ul>
    </div>
  )
}
