import { useEffect, useState } from 'react'
import { getPerson } from '../../api/people'
import { Button } from '../../components/Button'
import { t } from '../../i18n/t'
import { hasMore, icebreakers } from './icebreakers'

/** Ideas for the first message. Choosing one only writes it in the input, where it can still be changed. */
export function Ideas({ username, onChoose }: { username: string; onChoose: (text: string) => void }) {
  const [common, setCommon] = useState<string[] | null>(null)
  const [round, setRound] = useState(0)
  useEffect(() => {
    const request = new AbortController()
    getPerson(username, request.signal).then(
      (person) => setCommon(person.common),
      // Without the tags there are still ideas for everyone.
      () => !request.signal.aborted && setCommon([]),
    )
    return () => request.abort()
  }, [username])

  if (!common) return null
  return (
    <section aria-label={t('Ideas to break the ice')} className="flex flex-col gap-2 max-md:-m-1 max-md:min-h-0 max-md:flex-1 max-md:overflow-y-auto max-md:p-1">
      <div className="flex min-h-11 flex-wrap items-center justify-between gap-x-3">
        <h3>{t('Ideas to break the ice')}</h3>
        {hasMore(common) && (
          <Button look="quiet" size="small" onClick={() => setRound(round + 1)}>
            {t('Other ideas')}
          </Button>
        )}
      </div>
      <ul className="flex flex-col gap-2">
        {icebreakers(username, common, round).map((idea) => (
          <li key={idea}>
            <button
              type="button"
              onClick={() => onChoose(idea)}
              className="blob min-h-11 w-full cursor-pointer border-2 border-matcha-deep px-4 py-2 text-left break-words hover:bg-cream-high"
            >
              {idea}
            </button>
          </li>
        ))}
      </ul>
    </section>
  )
}
