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
import { useLiveEvents } from '../../live/live'
import { Loading, Mochi } from '../../mochi/Mochi'
import { Story } from '../../mochi/Story'
import { useSession } from '../../session/session'
import { Incomplete } from './Incomplete'
import { distance } from './PersonCard'

const genderNames = { woman: 'Woman', man: 'Man', 'non-binary': 'Non-binary' }
const seekNames = { woman: 'women', man: 'men', 'non-binary': 'non-binary people' }
const list = new Intl.ListFormat('en', { type: 'conjunction' })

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
    <h1 className="text-4xl">That’s you!</h1>
    <ButtonLink to="/profile">My profile</ButtonLink>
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
    <h1 className="text-4xl">We can’t find this person</h1>
    <p className="text-lg text-rice-dim">They may have left, or the address has a typo.</p>
    <TextLink to="/browse">Meet other people</TextLink>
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
            <p className="break-words text-rice-dim">{person.username}</p>
          </div>
          <Presence person={person} />
          {(person.squished || person.squishedYou) && (
            <p className="rounded-2xl border-2 border-sakura px-4 py-3 font-bold">
              {match
                ? 'You are a match.'
                : person.squishedYou
                  ? `${firstName} squished you. Squish back, and it’s a match.`
                  : `You squished ${firstName}.`}
            </p>
          )}
          {problem && <Notice kind="problem">{problem}</Notice>}
          <div className="flex flex-wrap gap-3">
            {!person.squished && (
              <Button look="squish" busy={busy} disabled={!hasPicture} onClick={() => act(squish)}>
                {person.squishedYou ? 'Squish back' : 'Squish'}
              </Button>
            )}
            {person.squished && !match && (
              <Button look="quiet" busy={busy} onClick={() => act(unsquish)}>
                Take my squish back
              </Button>
            )}
            {match && <ButtonLink to={`/chat/${username}`}>Chat</ButtonLink>}
            {match && (
              <Button look="danger" busy={busy} onClick={() => setAsking('end')}>
                End the match
              </Button>
            )}
          </div>
          {!hasPicture && !person.squished && (
            <p>
              To squish someone, <TextLink to="/profile">add a profile picture</TextLink> first.
            </p>
          )}
          <dl className="grid grid-cols-[auto_1fr] gap-x-5 gap-y-2 [&_dd]:min-w-0 [&_dd]:font-bold [&_dd]:break-words [&_dt]:text-rice-dim">
            <dt>Fame</dt>
            <dd>{person.fame} of 100</dd>
            <dt>Gender</dt>
            <dd>{genderNames[person.gender]}</dd>
            <dt>Wants to meet</dt>
            <dd>{person.seeks.length ? list.format(person.seeks.map((gender) => seekNames[gender])) : 'everyone'}</dd>
            {person.place && (
              <>
                <dt>Lives near</dt>
                <dd>
                  {person.place}
                  {person.km !== null && <span className="block font-normal text-rice-dim">{distance(person.km)}</span>}
                </dd>
              </>
            )}
          </dl>
        </div>
      </div>
      <Card>
        <h2 className="text-2xl">About {firstName}</h2>
        <p className="break-words whitespace-pre-wrap">{person.bio}</p>
        <ul aria-label="Interests" className="flex flex-wrap gap-2">
          {person.tags.map((tag) => {
            const common = person.common.includes(tag)
            return (
              <li
                key={tag}
                className={`blob px-3 py-1.5 font-bold break-all ${common ? 'bg-matcha text-night' : 'border-2 border-rice-dim'}`}
              >
                #{tag}
                {common && <span className="font-normal"> · you too</span>}
              </li>
            )
          })}
        </ul>
      </Card>
      <div className="flex flex-wrap items-center gap-3">
        <Button look="danger" size="small" busy={busy} onClick={() => setAsking('block')}>
          Block
        </Button>
        {person.reported ? (
          <p className="text-rice-dim">You reported this account as fake.</p>
        ) : (
          <Button look="danger" size="small" busy={busy} onClick={() => setAsking('report')}>
            Report as fake
          </Button>
        )}
      </div>

      {asking === 'block' && (
        <Question
          title={`Block ${firstName}?`}
          yes="Block"
          onNo={() => setAsking(null)}
          onYes={() =>
            void run(async () => {
              setAsking(null)
              await block(username)
              await navigate('/browse')
            })
          }
        >
          You won’t find each other any more, and squishes and chat end. We don’t tell them. You can undo it in your
          profile.
        </Question>
      )}
      {asking === 'report' && (
        <Question title="Report a fake account?" yes="Report" onNo={() => setAsking(null)} onYes={() => act(report)}>
          Use this if you think {firstName} isn’t who they say. We don’t tell them. To stop seeing them, block them too.
        </Question>
      )}
      {asking === 'end' && (
        <Question title="End the match?" yes="End the match" onNo={() => setAsking(null)} onYes={() => act(unsquish)}>
          The chat closes, and {firstName} will be told that the match ended.
        </Question>
      )}
      {scene && !asking && (
        <Dialog title={scene === 'match' ? 'It’s a match!' : 'The match ended'} onClose={() => setScene(null)}>
          <Story direction={scene === 'match' ? 'forwards' : 'backwards'} />
          <p>
            {scene === 'match'
              ? `You and ${firstName} squished each other.`
              : `You and ${firstName} are two separate mochi again.`}
          </p>
          <div className="flex flex-wrap gap-3">
            {scene === 'match' && <ButtonLink to={`/chat/${username}`}>Say hello</ButtonLink>}
            <Button look="quiet" onClick={() => setScene(null)}>
              Continue
            </Button>
          </div>
        </Dialog>
      )}
    </div>
  )
}

const Presence = ({ person }: { person: Stranger }) => (
  <p className="flex items-center gap-2">
    {person.online && <span aria-hidden="true" className="size-3 rounded-full bg-matcha-line" />}
    {person.online
      ? 'Online now'
      : person.lastSeen
        ? `Last here ${when(person.lastSeen)}`
        : 'Not here since joining'}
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
        alt={`Picture ${chosen + 1} of ${firstName}`}
        className="blob aspect-square w-full bg-night-raised object-contain"
      />
      {photos.length > 1 && (
        <ul className="grid grid-cols-5 gap-2">
          {photos.map((id, index) => (
            <li key={id}>
              <button
                type="button"
                aria-label={`Show picture ${index + 1}`}
                aria-pressed={index === chosen}
                onClick={() => setChosen(index)}
                className="blob w-full cursor-pointer overflow-hidden border-3 border-transparent aria-pressed:border-sakura"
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
        Cancel
      </Button>
    </div>
  </Dialog>
)
