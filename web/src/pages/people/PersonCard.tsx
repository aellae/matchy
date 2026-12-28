import type { Person } from '../../api/people'
import { Avatar } from '../../components/Avatar'

export const distance = (km: number) => (km < 1 ? 'In your area' : `${km.toLocaleString('en')} km away`)

const relation = ({ squished, squishedYou }: Person) => {
  if (squished && squishedYou) return 'It’s a match'
  if (squishedYou) return 'Squished you'
  return squished ? 'You squished them' : ''
}

export function PersonCard({ person }: { person: Person }) {
  const status = relation(person)
  return (
    <article className="flex h-full flex-col gap-3 rounded-3xl bg-night-raised p-4">
      <Avatar username={person.username} photo={person.photo} className="w-full" />
      <div>
        <h2 className="text-xl break-words">
          {person.firstName}, {person.age}
        </h2>
        <p className="text-sm break-words text-rice-dim">{person.place}</p>
      </div>
      <p className="text-sm font-bold">
        {distance(person.km)} · Fame {person.fame}
      </p>
      {person.common.length > 0 && (
        <p className="text-sm break-words">
          <span className="text-rice-dim">You both like </span>
          <span className="font-bold text-matcha">{person.common.map((tag) => `#${tag}`).join(' ')}</span>
        </p>
      )}
      {status && <p className="mt-auto text-sm font-bold text-sakura">{status}</p>}
    </article>
  )
}
