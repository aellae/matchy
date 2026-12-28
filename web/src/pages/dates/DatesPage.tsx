import { useCallback, useState } from 'react'
import { useSearchParams } from 'react-router'
import { getChats } from '../../api/chat'
import { answerDate, getDates, moveDate, proposeDate, type DateStatus, type Plan } from '../../api/dates'
import { Avatar } from '../../components/Avatar'
import { Button, ButtonLink } from '../../components/Button'
import { Dialog } from '../../components/Dialog'
import { Notice } from '../../components/Notice'
import { Retry } from '../../components/Retry'
import { TextLink } from '../../components/TextLink'
import { useAction } from '../../forms/useAction'
import { useLoad } from '../../forms/useLoad'
import { useLiveEvents } from '../../live/live'
import stitches from '../../mochi/assets/heart-stitched.png'
import { Loading, Mochi } from '../../mochi/Mochi'
import { DateForm } from './DateForm'
import { myZone, there, zoneName } from './time'

const isOpen = ({ status }: Plan) => status === 'proposed' || status === 'accepted'

export function DatesPage() {
  const load = useCallback(async (signal: AbortSignal) => {
    const [plans, matches] = await Promise.all([getDates(signal), getChats(signal)])
    return { plans, matches, now: Date.now() }
  }, [])
  const { data, error, reload } = useLoad(load)
  const [query, setQuery] = useSearchParams()
  const [changing, setChanging] = useState<Plan | null>(null)
  useLiveEvents((event) => {
    if (event.kind !== 'message' && event.kind !== 'call') reload()
  })

  if (error) return <Retry error={error} onRetry={reload} />
  if (!data) return <Loading />
  const { plans, matches, now } = data
  const ahead = plans.filter((plan) => Date.parse(plan.startsAt) > now)
  const past = plans.filter((plan) => Date.parse(plan.startsAt) <= now && plan.status === 'accepted').reverse()
  const asked = query.get('with')
  const close = () => {
    setQuery({}, { replace: true })
    setChanging(null)
  }
  return (
    <div className="flex w-full max-w-2xl flex-1 flex-col gap-6 self-center">
      <div className="flex flex-wrap items-center justify-between gap-4">
        <h1 className="text-4xl">Dates</h1>
        {matches.length > 0 && <Button onClick={() => setQuery({ with: '' })}>Plan a date</Button>}
      </div>
      {plans.length === 0 && (
        <div className="flex flex-col items-center gap-4 text-center">
          <Mochi who="them" pose="curious" className="size-32" />
          <p>{matches.length > 0 ? 'Nothing planned yet. Ask somebody out!' : 'You can plan a date with your matches. There are none yet.'}</p>
          {matches.length === 0 && <ButtonLink to="/browse">Meet people</ButtonLink>}
        </div>
      )}
      <ul className="flex flex-col gap-4">
        {ahead.map((plan) => (
          <li key={plan.id}>
            <Entry
              plan={plan}
              matched={matches.some(({ username }) => username === plan.username)}
              onChange={() => setChanging(plan)}
              onDone={reload}
            />
          </li>
        ))}
      </ul>
      {past.length > 0 && (
        <section className="flex flex-col gap-4">
          <h2 className="text-2xl">In the last month</h2>
          <ul className="flex flex-col gap-2">
            {past.map((plan) => (
              <li key={plan.id} className="rounded-2xl bg-night-raised p-4">
                <strong>{plan.firstName}</strong>, {plan.place}
                <span className="block text-sm text-rice-dim">{there(plan.startsAt, plan.zone)}</span>
              </li>
            ))}
          </ul>
        </section>
      )}
      {changing ? (
        <Dialog title={`Change the date with ${changing.firstName}`} onClose={close}>
          <DateForm
            who={[]}
            plan={changing}
            onClose={close}
            onSend={async (_, proposal) => {
              await moveDate(changing, proposal)
              close()
              reload()
            }}
          />
        </Dialog>
      ) : (
        asked !== null &&
        matches.length > 0 && (
          <Dialog title="Plan a date" onClose={close}>
            <DateForm
              who={matches}
              first={asked}
              onClose={close}
              onSend={async (username, proposal) => {
                await proposeDate(username, proposal)
                close()
                reload()
              }}
            />
          </Dialog>
        )
      )}
    </div>
  )
}

function describe({ status, mine, firstName }: Plan) {
  switch (status) {
    case 'accepted':
      return 'It’s a date!'
    case 'declined':
      return mine ? `${firstName} said no.` : 'You said no.'
    case 'cancelled':
      return 'Cancelled.'
    case 'proposed':
      return mine ? `Waiting for ${firstName} to answer.` : `${firstName} is asking you out.`
  }
}

type EntryProps = { plan: Plan; matched: boolean; onChange: () => void; onDone: () => void }

function Entry({ plan, matched, onChange, onDone }: EntryProps) {
  const { busy, problem, run } = useAction()
  const { firstName, status, mine, zone, startsAt } = plan
  const open = matched && isOpen(plan)
  const answer = (choice: DateStatus) =>
    void run(async () => {
      // Shows how things are now, also after a refusal.
      await answerDate(plan, choice).finally(onDone)
    })
  const here = myZone()
  return (
    <article
      aria-label={`Date with ${firstName}`}
      className={`flex flex-col gap-4 rounded-3xl bg-night-raised p-5 ${status === 'accepted' ? 'border-2 border-matcha' : ''}`}
    >
      <div className="flex items-center gap-4">
        <Avatar username={plan.username} photo={plan.photo} className="size-14 shrink-0" />
        <div className="min-w-0 flex-1">
          <h2 className="text-xl break-words">{plan.place}</h2>
          <p>
            with <TextLink to={`/people/${plan.username}`}>{firstName}</TextLink>
          </p>
        </div>
        {status === 'accepted' && <img src={stitches} alt="" className="size-10 shrink-0" />}
      </div>
      <p className={isOpen(plan) ? '' : 'line-through'}>
        <time dateTime={startsAt}>{there(startsAt, zone)}</time>
        {zone !== here && <span className="block text-sm text-rice-dim">{zoneName(zone)} time. For you: {there(startsAt, here)}</span>}
      </p>
      <p className="font-bold">{describe(plan)}</p>
      {problem && <Notice kind="problem">{problem}</Notice>}
      {open && (
        <div className="flex flex-wrap gap-3">
          {status === 'proposed' && !mine && (
            <>
              <Button size="small" busy={busy} onClick={() => answer('accepted')}>
                Yes, let’s go
              </Button>
              <Button look="danger" size="small" busy={busy} onClick={() => answer('declined')}>
                No, thanks
              </Button>
            </>
          )}
          <Button look="quiet" size="small" busy={busy} onClick={onChange}>
            {mine || status === 'accepted' ? 'Change' : 'Suggest another time or place'}
          </Button>
          {(mine || status === 'accepted') && (
            <Button look="danger" size="small" busy={busy} onClick={() => answer('cancelled')}>
              Cancel the date
            </Button>
          )}
        </div>
      )}
    </article>
  )
}
