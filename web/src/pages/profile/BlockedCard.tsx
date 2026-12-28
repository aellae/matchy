import { useCallback } from 'react'
import { getEncounters, unblock } from '../../api/people'
import { Avatar } from '../../components/Avatar'
import { Button } from '../../components/Button'
import { Card } from '../../components/Card'
import { Notice } from '../../components/Notice'
import { useAction } from '../../forms/useAction'
import { useLoad } from '../../forms/useLoad'
import { t } from '../../i18n/t'

/** The only place where blocked people still appear. Hidden while there are none. */
export function BlockedCard() {
  const { data: people, reload } = useLoad(useCallback((signal: AbortSignal) => getEncounters('you-blocked', signal), []))
  const { busy, problem, run } = useAction()
  if (!people?.length) return null
  return (
    <Card>
      <h2 className="text-2xl">{t('People you blocked')}</h2>
      <p className="text-rice-dim">{t('You can’t find each other. Unblocking doesn’t bring back a squish or a match.')}</p>
      {problem && <Notice kind="problem">{problem}</Notice>}
      <ul className="flex flex-col gap-3">
        {people.map(({ username, firstName }) => (
          <li key={username} className="flex flex-wrap items-center gap-3">
            <Avatar username={username} photo="" className="size-12" />
            <span className="min-w-0 flex-1 font-bold break-words">
              {firstName} <span className="font-normal text-rice-dim">{username}</span>
            </span>
            <Button
              look="quiet"
              size="small"
              busy={busy}
              aria-label={t('Unblock {name}', { name: username })}
              onClick={() =>
                void run(async () => {
                  await unblock(username)
                  reload()
                })
              }
            >
              {t('Unblock')}
            </Button>
          </li>
        ))}
      </ul>
    </Card>
  )
}
