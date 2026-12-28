import { ButtonLink } from '../components/Button'
import { Mochi } from '../mochi/Mochi'
import { useSession } from '../session/session'
import { t } from '../i18n/t'

/** You arrive from the left, someone new from the right. */
export function Home() {
  const { user } = useSession()
  return (
    <div className="grid grid-cols-2 items-end gap-x-4 gap-y-8 md:grid-cols-[1fr_auto_1fr] md:items-center">
      <Mochi who="you" pose="wonder" className="arrive-you w-full max-w-60 justify-self-end md:justify-self-center" />
      <Mochi
        who="them"
        pose="wonder"
        className="arrive-them w-full max-w-60 md:order-last md:justify-self-center"
      />
      <div className="col-span-2 flex max-w-md flex-col gap-4 justify-self-center text-center md:col-span-1">
        <h1 className="text-4xl leading-tight sm:text-5xl">{user ? t('Hi, {name}!', { name: user.firstName }) : t('Two mochi, one heart')}</h1>
        <p className="text-lg text-rice-dim">
          {user
            ? t('Somebody out there likes what you like. Go and say hello.')
            : t('Meet people nearby who like what you like. Squish each other, and it’s a match.')}
        </p>
        {user && (
          <div className="flex flex-wrap justify-center gap-3">
            <ButtonLink to="/browse">{t('Meet people')}</ButtonLink>
            <ButtonLink to="/profile" look="quiet">
              {t('My profile')}
            </ButtonLink>
          </div>
        )}
        {user === null && (
          <div>
            <ButtonLink to="/join">{t('Join Matchy')}</ButtonLink>
          </div>
        )}
      </div>
    </div>
  )
}
