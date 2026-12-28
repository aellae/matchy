import { getProviders, oauthAddress } from '../../api/oauth'
import { useLoad } from '../../forms/useLoad'
import { t } from '../../i18n/t'

/** Ways in with another site. Shows nothing when none is set up. */
export function OtherSites() {
  const { data: sites } = useLoad(getProviders)
  if (!sites?.length) return null
  return (
    <div className="flex flex-col gap-3 border-t-2 border-night-high pt-5">
      {sites.map(({ id, name }) => (
        // An ordinary link: the server leads to the other site.
        <a
          key={id}
          href={oauthAddress(id)}
          className="blob squash inline-flex min-h-12 items-center justify-center border-2 border-rice-dim px-6 py-2 text-lg font-extrabold"
        >
          {t('Continue with {name}', { name })}
        </a>
      ))}
    </div>
  )
}
