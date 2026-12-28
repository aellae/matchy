import { useState } from 'react'
import { useSearchParams } from 'react-router'
import { getLogins, oauthAddress, oauthProblem, unlink, type Provider } from '../../api/oauth'
import { Button } from '../../components/Button'
import { Card } from '../../components/Card'
import { Notice } from '../../components/Notice'
import { useAction } from '../../forms/useAction'
import { useLoad } from '../../forms/useLoad'
import { t } from '../../i18n/t'

/** Connects other sites, for signing in. Hidden when none is set up. */
export function LoginsCard() {
  const { data } = useLoad(getLogins)
  const [changed, setChanged] = useState<Provider[]>()
  const [query] = useSearchParams()
  const { busy, problem, run } = useAction()
  const sites = changed ?? data
  const shown = problem || oauthProblem(query.get('problem'))
  if (!sites?.length) return null
  return (
    <Card>
      <h2 className="text-2xl">{t('Other ways to sign in')}</h2>
      {shown && <Notice kind="problem">{shown}</Notice>}
      <ul className="flex flex-col gap-3">
        {sites.map(({ id, name, linked }) => (
          <li key={id} className="flex flex-wrap items-center justify-between gap-3">
            <span>
              <strong>{name}</strong> <span className="text-ink-dim">{linked ? t('connected') : t('not connected')}</span>
            </span>
            {linked ? (
              <Button look="quiet" size="small" busy={busy} onClick={() => void run(async () => setChanged(await unlink(id)))}>
                {t('Disconnect {name}', { name })}
              </Button>
            ) : (
              <a href={oauthAddress(id, true)} className="flex min-h-11 items-center font-bold text-matcha-deep underline underline-offset-4">
                {t('Connect {name}', { name })}
              </a>
            )}
          </li>
        ))}
      </ul>
    </Card>
  )
}
