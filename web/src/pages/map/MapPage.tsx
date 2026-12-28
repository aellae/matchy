import { useCallback, useState } from 'react'
import { Link } from 'react-router'
import { getMap, type Mapped, type PeopleMap } from '../../api/people'
import { getProfile } from '../../api/profile'
import { Avatar } from '../../components/Avatar'
import { Retry } from '../../components/Retry'
import { TextLink } from '../../components/TextLink'
import { useLoad } from '../../forms/useLoad'
import { Loading } from '../../mochi/Mochi'
import { Incomplete } from '../people/Incomplete'
import { WorldMap } from './WorldMap'
import { t } from '../../i18n/t'

type Loaded = { shown: boolean; map: PeopleMap } | null

/** People who chose to be on the map, at a point in their area. */
export function MapPage() {
  const load = useCallback(async (signal: AbortSignal): Promise<Loaded> => {
    // Asked first: a refusal by the server would show up in the console.
    const profile = await getProfile(signal)
    return profile.missing.length > 0 ? null : { shown: profile.onMap, map: await getMap(signal) }
  }, [])
  const { data, error, reload } = useLoad(load)
  const [group, setGroup] = useState<Mapped[]>([])

  if (error) return <Retry error={error} onRetry={reload} />
  if (data === undefined) return <Loading />
  if (data === null) return <Incomplete />
  const { shown, map } = data
  return (
    <>
      <div>
        <h1 className="text-4xl">{t('Around you')}</h1>
        <p className="text-lg text-rice-dim">
          {t('People who fit and chose to be on the map. Each one is shown somewhere in their area, not where they are.')}
        </p>
      </div>
      <p>
        {shown ? t('You are on the map too.') : t('You are not on the map.')}{' '}
        <TextLink to="/profile#map">{shown ? t('Change this') : t('Join it from your profile')}</TextLink>
      </p>
      {map.people.length === 0 && <p>{t('Nobody who fits is on the map yet.')}</p>}
      <WorldMap home={map.home} people={map.people} onGroup={setGroup} />
      {group.length > 0 && (
        <section aria-label={t('People here')} className="flex flex-col gap-4">
          <h2 className="text-2xl">{t('{n} people here', { n: group.length })}</h2>
          <ul className="grid gap-3 sm:grid-cols-2 lg:grid-cols-3">
            {group.map((person) => (
              <li key={person.username}>
                <Link
                  to={`/people/${person.username}`}
                  className="flex items-center gap-3 rounded-3xl bg-night-raised p-3 font-bold"
                >
                  <Avatar username={person.username} photo={person.photo} className="size-14 shrink-0" />
                  <span className="min-w-0 break-words">
                    {person.firstName}, {person.age}
                    <span className="block text-sm font-normal text-rice-dim">{person.place}</span>
                  </span>
                </Link>
              </li>
            ))}
          </ul>
        </section>
      )}
      <p className="text-sm text-rice-dim">
        {t('The map is drawn by OpenStreetMap, so its servers see your internet address and which area you look at. They never learn who you are here or who is on the map.')}
      </p>
    </>
  )
}
