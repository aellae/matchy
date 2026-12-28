import { Link } from 'react-router'
import type { Person } from '../../api/people'
import { Avatar } from '../../components/Avatar'
import { language } from '../../i18n/language'
import { t } from '../../i18n/t'

export const distance = (km: number | null) => (km === null ? '' : km < 1 ? t('In your area') : t('{km} km away', { km: km.toLocaleString(language) }))

export const relation = ({ squished, squishedYou }: Person) => {
  if (squished && squishedYou) return t('It’s a match')
  if (squishedYou) return t('Squished you')
  return squished ? t('You squished them') : ''
}

export function PersonCard({ person, note }: { person: Person; note?: string }) {
  const status = relation(person)
  return (
    <article className="relative flex h-full flex-col gap-3 dough bg-cream-raised p-4">
      <Avatar username={person.username} photo={person.photo} className="w-full" />
      <div>
        <h2 className="text-xl break-words">
          {/* The link covers the whole card. */}
          <Link to={`/people/${person.username}`} className="after:absolute after:inset-0 after:rounded-3xl">
            {person.firstName}, {person.age}
          </Link>
        </h2>
        <p className="text-sm break-words text-ink-dim">{person.place}</p>
      </div>
      <p className="text-sm font-bold">
        {[distance(person.km), t('Fame {n}', { n: person.fame })].filter(Boolean).join(' · ')}
      </p>
      {person.common.length > 0 && (
        <p className="text-sm break-words">
          <span className="text-ink-dim">{t('You both like')} </span>
          <span className="font-bold text-matcha-deep">{person.common.map((tag) => `#${tag}`).join(' ')}</span>
        </p>
      )}
      {note && <p className="text-sm text-ink-dim">{note}</p>}
      {status && <p className="mt-auto text-sm font-bold text-sakura-deep">{status}</p>}
    </article>
  )
}
