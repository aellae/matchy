import { useEffect, useLayoutEffect, useState } from 'react'
import { useLocation, useSearchParams } from 'react-router'
import { ApiError } from '../../api/client'
import { findPeople, sorts, type Found } from '../../api/people'
import { getProfile, type Preferences } from '../../api/profile'
import { Button } from '../../components/Button'
import { Notice } from '../../components/Notice'
import { TextLink } from '../../components/TextLink'
import { useAction } from '../../forms/useAction'
import { Loading, Mochi } from '../../mochi/Mochi'
import { Filters } from './Filters'
import { Incomplete } from './Incomplete'
import { PersonCard } from './PersonCard'
import { hasAny, none, withPreferences } from './preferences'
import { amend, recall, remember } from './remembered'
import { useSession } from '../../session/session'
import { t } from '../../i18n/t'

const texts = {
  suggestions: {
    title: t('Someone for you'),
    intro: t('People nearby who fit what you both look for.'),
    empty: t('Nobody new fits right now. Loosen the filters, or come back later.'),
  },
  search: {
    title: t('Search'),
    intro: t('Look for someone by age, fame, place and interests.'),
    empty: t('Nobody fits all of that. Try fewer conditions.'),
  },
}
const sortNames = { best: t('Best fit'), distance: t('Distance'), age: t('Age'), fame: t('Fame'), tags: t('Common tags') }

type State = { found?: Found; error?: ApiError; incomplete?: boolean }

/** Adds a page to a list. The list can move between two pages, so somebody could come twice. */
function join(found: Found, page: Found): Found {
  const known = new Set(found.people.map((person) => person.username))
  const people = [...found.people, ...page.people.filter((person) => !known.has(person.username))]
  return { ...page, people, total: page.people.length === 0 ? people.length : page.total }
}

export function PeoplePage({ list }: { list: 'suggestions' | 'search' }) {
  const [query, setQuery] = useSearchParams()
  // The browser's history gives each visit its own key, so only going back finds an old list.
  const id = `${useSession().user?.username} ${useLocation().key}`
  const [left] = useState(() => recall(id))
  const [state, setState] = useState<State>(left ? { found: left.found } : {})
  const [open, setOpen] = useState(left?.open ?? list === 'search')
  /** Empty until the profile is here, and always for the search. */
  const [preferences, setPreferences] = useState<Preferences>(left?.preferences ?? none)
  const [attempt, setAttempt] = useState(0)
  const more = useAction()
  const key = query.toString()
  const text = texts[list]

  // Before the first paint, so that the top of the list doesn't flash by.
  useLayoutEffect(() => {
    if (left) window.scrollTo(0, left.y)
  }, [left])
  // Stops before the next page is painted, which would scroll too.
  useLayoutEffect(() => {
    const note = () => amend(id, { y: window.scrollY })
    window.addEventListener('scroll', note, { passive: true })
    return () => window.removeEventListener('scroll', note)
  }, [id])
  useEffect(() => amend(id, { open }), [id, open, state])

  useEffect(() => {
    const request = new AbortController()
    const load = async () => {
      // Asked first: a refusal by the server would show up in the console.
      const profile = await getProfile(request.signal)
      if (profile.missing.length > 0) return { incomplete: true }
      const start = list === 'suggestions' ? profile.preferences : none
      setPreferences(start)
      const limits = withPreferences(new URLSearchParams(key), start)
      let found = await findPeople(list, limits, 0, request.signal)
      // An old list is on screen already. It is asked for again, as long as it was:
      // somebody in it may be squished or blocked by now.
      const known = recall(id)
      while (known && found.people.length < Math.min(known.found.people.length, found.total)) {
        const longer = join(found, await findPeople(list, limits, found.people.length, request.signal))
        if (longer.people.length === found.people.length) break
        found = longer
      }
      remember(id, { found, preferences: start, open: list === 'search', y: known?.y ?? window.scrollY })
      return { found }
    }
    load().then(setState, (reason: unknown) => {
      if (request.signal.aborted) return
      const error = reason instanceof ApiError ? reason : new ApiError(0, 'unexpected', t('Something went wrong. Please try again.'))
      setState({ error })
    })
    return () => request.abort()
  }, [list, key, id, attempt])

  const { found, error, incomplete } = state
  const asked = withPreferences(query, preferences)
  const change = (next: URLSearchParams) => setQuery(next)
  const set = (name: string, value: string) => {
    const next = new URLSearchParams(query)
    if (value) next.set(name, value)
    else next.delete(name)
    change(next)
  }
  const showMore = () =>
    more.run(async () => {
      if (!found) return
      const longer = join(found, await findPeople(list, asked, found.people.length))
      amend(id, { found: longer })
      setState({ found: longer })
    })

  if (incomplete) return <Incomplete />
  if (!found && !error) return <Loading />
  return (
    <div className="flex flex-1 flex-col gap-6">
      <div>
        <h1 className="text-4xl">{text.title}</h1>
        <p className="text-lg text-ink-dim">{text.intro}</p>
        {hasAny(preferences) && (
          <p>
            {t('Your saved preferences are the starting point.')} <TextLink to="/profile#preferences">{t('Change them')}</TextLink>
          </p>
        )}
      </div>
      <div className="flex flex-wrap items-end gap-3">
        <label className="flex flex-col gap-1.5 font-bold">
          {t('Sort by')}
          <select
            value={query.get('sort') ?? 'best'}
            onChange={(event) => set('sort', event.target.value === 'best' ? '' : event.target.value)}
            className="min-h-11 rounded-2xl border-2 border-ink-dim bg-cream-raised px-3 font-normal"
          >
            {sorts.map((sort) => (
              <option key={sort} value={sort}>
                {sortNames[sort]}
              </option>
            ))}
          </select>
        </label>
        <Button
          look="quiet"
          size="small"
          aria-pressed={query.get('reverse') === 'true'}
          onClick={() => set('reverse', query.get('reverse') === 'true' ? '' : 'true')}
        >
          {query.get('reverse') === 'true' ? t('↑ Reversed') : t('↓ Reverse')}
        </Button>
        <Button look="quiet" size="small" aria-expanded={open} onClick={() => setOpen(!open)}>
          {t('Filters')}
        </Button>
      </div>
      {open && (
        <Filters
          // A new address brings its own values into the form.
          key={`${key} ${found?.near?.id ?? ''}`}
          query={asked}
          saved={Object.fromEntries(Object.entries(preferences).filter(([, limit]) => limit !== null))}
          near={found?.near}
          withPlace={list === 'search'}
          problems={error?.fields ?? {}}
          onApply={change}
        />
      )}
      {error && (
        <>
          <Notice kind="problem">{error.message}</Notice>
          {Object.keys(error.fields).length === 0 && (
            <Button look="quiet" className="self-start" onClick={() => setAttempt(attempt + 1)}>
              {t('Try again')}
            </Button>
          )}
        </>
      )}
      {found && (
        <>
          <p role="status" className="text-ink-dim">
            {found.total === 1 ? t('1 person') : t('{n} people', { n: found.total })}
          </p>
          {found.total === 0 && (
            <div className="flex flex-col items-center gap-3 text-center">
              <Mochi who="them" pose="peek" className="size-32" />
              <p className="max-w-md">{text.empty}</p>
            </div>
          )}
          <ul className="grid grid-cols-2 gap-3 sm:gap-5 md:grid-cols-3 lg:grid-cols-4">
            {found.people.map((person) => (
              <li key={person.username}>
                <PersonCard person={person} />
              </li>
            ))}
          </ul>
          {more.problem && <Notice kind="problem">{more.problem}</Notice>}
          {found.people.length < found.total && (
            <Button look="quiet" className="self-center" busy={more.busy} onClick={() => void showMore()}>
              {t('Show more')}
            </Button>
          )}
        </>
      )}
    </div>
  )
}
