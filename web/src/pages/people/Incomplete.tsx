import { ButtonLink } from '../../components/Button'
import { Mochi } from '../../mochi/Mochi'
import { t } from '../../i18n/t'

export const Incomplete = () => (
  <div className="flex flex-col items-center gap-4 text-center">
    <Mochi who="you" pose="curious" className="size-40" />
    <h1 className="text-4xl">{t('First, tell us about you')}</h1>
    <p className="max-w-md text-lg text-rice-dim">{t('We need your profile and your location to find people who fit.')}</p>
    <ButtonLink to="/profile">{t('Complete my profile')}</ButtonLink>
  </div>
)
