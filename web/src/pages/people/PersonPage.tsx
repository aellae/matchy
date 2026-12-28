import { useCallback, useEffect, useRef, useState, type ReactNode } from 'react'
import { useNavigate, useParams } from 'react-router'
import { block, getPerson, report, squish, unsquish, visit, type Stranger } from '../../api/people'
import { getProfile, photoUrl } from '../../api/profile'
import { Avatar } from '../../components/Avatar'
import { Button, ButtonLink } from '../../components/Button'
import { Card } from '../../components/Card'
import { Dialog } from '../../components/Dialog'
import { Notice } from '../../components/Notice'
import { Retry } from '../../components/Retry'
import { TextLink } from '../../components/TextLink'
import { when } from '../../components/when'
import { useAction } from '../../forms/useAction'
import { useLoad } from '../../forms/useLoad'
import { language } from '../../i18n/language'
import { useLiveEvents } from '../../live/live'
import { Loading, Mochi } from '../../mochi/Mochi'
import { Story } from '../../mochi/Story'
import { useSession } from '../../session/session'
import { Incomplete } from './Incomplete'
import { distance } from './PersonCard'
import { rich, t } from '../../i18n/t'

const genderNames = { woman: t('Woman'), man: t('Man'), 'non-binary': t('Non-binary') }
const seekNames = { woman: t('women'), man: t('men'), 'non-binary': t('non-binary people') }
const list = new Intl.ListFormat(language, { type: 'conjunction' })

const isMatch = (person: Stranger) => person.squished && person.squishedYou

export function PersonPage() {
  const { username = '' } = useParams()
  const { user } = useSession()
  // Another person means another page, with nothing left over from the last.
  if (user?.username.toLowerCase() === username.toLowerCase()) return <Yourself />
  return <Person key={username} username={username} />
}

const Yourself = () => (
  <div className="flex flex-col items-center gap-4 text-center">
    <Mochi who="you" pose="wonder" className="size-40" />
    <h1 className="text-4xl">{t('That’s you!')}</h1>
    <ButtonLink to="/profile">{t('My profile')}</ButtonLink>
  </div>
)

function Person({ username }: { username: string }) {
  const { data, error, reload } = useLoad(
    useCallback(
      async (signal: AbortSignal) => {
        // Asked first, so that an unfinished profile gets help and not a refusal.
        const own = await getProfile(signal)
        if (own.missing.length > 0) return { own }
        return { own, person: await visit(username, signal) }
      },
      [username],
    ),
  )
  if (error?.status === 404) return <Gone />
  if (error) return <Retry error={error} onRetry={reload} />
  if (!data) return <Loading />
  if (!data.person) return <Incomplete />
  return <Shown first={data.person} hasPicture={data.own.photos.length > 0} />
}

const Gone = () => (
  <div className="flex flex-col items-center gap-4 text-center">
    <Mochi who="them" pose="peek" className="size-40" />
    <h1 className="text-4xl">{t('We can’t find this person')}</h1>
    <p className="text-lg text-ink-dim">{t('They may have left, or the address has a typo.')}</p>
    <TextLink to="/browse">{t('Meet other people')}</TextLink>
  </div>
)

function Shown({ first, hasPicture }: { first: Stranger; hasPicture: boolean }) {
  const [person, setPerson] = useState<Stranger | null>(first)
  const [scene, setScene] = useState<'match' | 'end' | null>(null)
  const [asking, setAsking] = useState<'block' | 'report' | 'end' | null>(null)
  const matched = useRef(isMatch(first))
  const { busy, problem, run } = useAction()
  const navigate = useNavigate()
  const { username } = first

  const show = useCallback((next: Stranger) => {
    // The same scene, whoever of the two made it happen.
    if (isMatch(next) !== matched.current) setScene(isMatch(next) ? 'match' : 'end')
    matched.current = isMatch(next)
    setPerson(next)
  }, [])
  const refresh = useCallback(() => {
    getPerson(username).then(show, (reason: { status?: number }) => {
      if (reason.status === 404) setPerson(null)
    })
  }, [username, show])

  useLiveEvents((event) => {
    if (event.kind === 'connected' || (event.kind === 'changed' && event.username === username)) refresh()
  })
  // Nobody announces when they come and go, so the page asks now and then.
  useEffect(() => {
    const timer = setInterval(() => document.visibilityState === 'visible' && refresh(), 30_000)
    return () => clearInterval(timer)
  }, [refresh])

  if (!person) return <Gone />
  const { firstName } = person
  const match = isMatch(person)
  const act = (action: (name: string) => Promise<Stranger>) =>
    void run(async () => {
      setAsking(null)
      show(await action(username))
    })

  return (
    <div className="flex flex-1 flex-col gap-6">
      <div className="grid items-start gap-6 md:grid-cols-2 md:gap-10">
        <Pictures key={person.photos.join()} person={person} />
        <div className="flex min-w-0 flex-col gap-5">
          <div>
            <h1 className="text-4xl break-words">
              {firstName} {person.lastName}, {person.age}
            </h1>
            <p className="break-words text-ink-dim">{person.username}</p>
          </div>
          <Presence person={person} />
          {(person.squished || person.squishedYou) && (
            <p className="rounded-2xl border-2 border-sakura-line px-4 py-3 font-bold">
              {match
                ? t('You are a match.')
                : person.squishedYou
                  ? t('{name} squished you. Squish back, and it’s a match.', { name: firstName })
                  : t('You squished {name}.', { name: firstName })}
            </p>
          )}
          {problem && <Notice kind="problem">{problem}</Notice>}
          <div className="flex flex-wrap gap-3">
            {!person.squished && (
              <Button look="squish" busy={busy} disabled={!hasPicture} onClick={() => act(squish)}>
                {person.squishedYou ? t('Squish back') : t('Squish')}
              </Button>
            )}
            {person.squished && !match && (
              <Button look="quiet" busy={busy} onClick={() => act(unsquish)}>
                {t('Take my squish back')}
              </Button>
            )}
            {match && <ButtonLink to={`/chat/${username}`}>{t('Chat')}</ButtonLink>}
            {match && (
              <Button look="danger" busy={busy} onClick={() => setAsking('end')}>
                {t('End the match')}
              </Button>
            )}
          </div>
          {!hasPicture && !person.squished && (
            <p>
              {rich('To squish someone, {link} first.', { link: <TextLink to="/profile">{t('add a profile picture')}</TextLink> })}
            </p>
          )}
          <dl className="grid grid-cols-[auto_1fr] gap-x-5 gap-y-2 [&_dd]:min-w-0 [&_dd]:font-bold [&_dd]:break-words [&_dt]:text-ink-dim">
            <dt>{t('Fame')}</dt>
            <dd>{t('{n} of 100', { n: person.fame })}</dd>
            <dt>{t('Gender')}</dt>
            <dd>{genderNames[person.gender]}</dd>
            <dt>{t('Wants to meet')}</dt>
            <dd>{person.seeks.length ? list.format(person.seeks.map((gender) => seekNames[gender])) : t('everyone')}</dd>
            {person.place && (
              <>
                <dt>{t('Lives near')}</dt>
                <dd>
                  {person.place}
                  {person.km !== null && <span className="block font-normal text-ink-dim">{distance(person.km)}</span>}
                </dd>
              </>
            )}
          </dl>
        </div>
      </div>
      <Card>
        <h2 className="text-2xl">{t('About {name}', { name: firstName })}</h2>
        <p className="break-words whitespace-pre-wrap">{person.bio}</p>
        <ul aria-label={t('Interests')} className="flex flex-wrap gap-2">
          {person.tags.map((tag) => {
            const common = person.common.includes(tag)
            return (
              <li
                key={tag}
                className={`blob px-3 py-1.5 font-bold break-all ${common ? 'bg-matcha text-ink' : 'border-2 border-ink-dim'}`}
              >
                #{tag}
                {common && <span className="font-normal"> · {t('you too')}</span>}
              </li>
            )
          })}
        </ul>
      </Card>
      <div className="flex flex-wrap items-center gap-3">
        <Button look="danger" size="small" busy={busy} onClick={() => setAsking('block')}>
          {t('Block')}
        </Button>
        {person.reported ? (
          <p className="text-ink-dim">{t('You reported this account as fake.')}</p>
        ) : (
          <Button look="danger" size="small" busy={busy} onClick={() => setAsking('report')}>
            {t('Report as fake')}
          </Button>
        )}
      </div>

      {asking === 'block' && (
        <Question
          title={t('Block {name}?', { name: firstName })}
          yes={t('Block')}
          onNo={() => setAsking(null)}
          onYes={() =>
            void run(async () => {
              setAsking(null)
              await block(username)
              await navigate('/browse')
            })
          }
        >
          {t('You won’t find each other any more, and squishes and chat end. We don’t tell them. You can undo it in your profile.')}
        </Question>
      )}
      {asking === 'report' && (
        <Question title={t('Report a fake account?')} yes={t('Report')} onNo={() => setAsking(null)} onYes={() => act(report)}>
          {t('Use this if you think {name} isn’t who they say. We don’t tell them. To stop seeing them, block them too.', { name: firstName })}
        </Question>
      )}
      {asking === 'end' && (
        <Question title={t('End the match?')} yes={t('End the match')} onNo={() => setAsking(null)} onYes={() => act(unsquish)}>
          {t('The chat closes, and {name} will be told that the match ended.', { name: firstName })}
        </Question>
      )}
      {scene && !asking && (
        <Dialog title={scene === 'match' ? t('It’s a match!') : t('The match ended')} onClose={() => setScene(null)}>
          <Story direction={scene === 'match' ? 'forwards' : 'backwards'} />
          <p>
            {scene === 'match'
              ? t('You and {name} squished each other.', { name: firstName })
              : t('You and {name} are two separate mochi again.', { name: firstName })}
          </p>
          <div className="flex flex-wrap gap-3">
            {scene === 'match' && <ButtonLink to={`/chat/${username}`}>{t('Say hello')}</ButtonLink>}
            <Button look="quiet" onClick={() => setScene(null)}>
              {t('Continue')}
            </Button>
          </div>
        </Dialog>
      )}
    </div>
  )
}

const Presence = ({ person }: { person: Stranger }) => (
  <p className="flex items-center gap-2">
    {person.online && <span aria-hidden="true" className="size-3 rounded-full bg-matcha-deep" />}
    {person.online
      ? t('Online now')
      : person.lastSeen
        ? t('Last here {when}', { when: when(person.lastSeen) })
        : t('Not here since joining')}
  </p>
)

function Pictures({ person }: { person: Stranger }) {
  const [chosen, setChosen] = useState(0)
  const { photos, firstName, username } = person
  if (photos.length === 0) return <Avatar username={username} photo="" className="w-full max-w-md" />
  return (
    <div className="flex flex-col gap-3">
      <img
        src={photoUrl(photos[chosen]!)}
        alt={t('Picture {n} of {name}', { n: chosen + 1, name: firstName })}
        className="blob aspect-square w-full bg-cream-raised object-contain"
      />
      {photos.length > 1 && (
        <ul className="grid grid-cols-5 gap-2">
          {photos.map((id, index) => (
            <li key={id}>
              <button
                type="button"
                aria-label={t('Show picture {n}', { n: index + 1 })}
                aria-pressed={index === chosen}
                onClick={() => setChosen(index)}
                className="blob w-full cursor-pointer overflow-hidden border-3 border-transparent aria-pressed:border-sakura-deep"
              >
                <img src={photoUrl(id)} alt="" className="aspect-square w-full object-cover" />
              </button>
            </li>
          ))}
        </ul>
      )}
    </div>
  )
}

type QuestionProps = { title: string; yes: string; onYes: () => void; onNo: () => void; children: ReactNode }

const Question = ({ title, yes, onYes, onNo, children }: QuestionProps) => (
  <Dialog title={title} onClose={onNo}>
    <p>{children}</p>
    <div className="flex flex-wrap gap-3">
      <Button look="danger" onClick={onYes}>
        {yes}
      </Button>
      <Button look="quiet" onClick={onNo}>
        {t('Cancel')}
      </Button>
    </div>
  </Dialog>
)
