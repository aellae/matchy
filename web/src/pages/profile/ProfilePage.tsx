import { useCallback, useEffect, useState } from 'react'
import { ApiError } from '../../api/client'
import { getProfile, type Missing, type OwnProfile } from '../../api/profile'
import { Button } from '../../components/Button'
import { Notice } from '../../components/Notice'
import { language } from '../../i18n/language'
import { Loading } from '../../mochi/Mochi'
import { AboutCard } from './AboutCard'
import { AccountCard } from './AccountCard'
import { BlockedCard } from './BlockedCard'
import { LocationCard } from './LocationCard'
import { LoginsCard } from './LoginsCard'
import { MapCard } from './MapCard'
import { PhotosCard } from './PhotosCard'
import { PreferencesCard } from './PreferencesCard'
import { LeaveQuestion, useUnsaved, type EditedCard } from './Unsaved'
import { t } from '../../i18n/t'

/** Each card saves its own part and hands back the profile as the server has it. */
export type CardProps = { profile: OwnProfile; onChange: (profile: OwnProfile) => void }
/** For cards with a form of their own: says when it holds changes, and when they are saved. */
export type FormCardProps = CardProps & { onEdited: (card: EditedCard, edited: boolean) => void }

const names: Record<Missing, string> = {
  gender: t('your gender'),
  bio: t('a few words about you'),
  tags: t('your interests'),
  location: t('where you are'),
}
const list = new Intl.ListFormat(language, { type: 'conjunction' })

export function ProfilePage() {
  const [profile, setProfile] = useState<OwnProfile | null>(null)
  const [problem, setProblem] = useState('')
  const { unsaved, onEdited } = useUnsaved()

  const load = useCallback((signal?: AbortSignal) => {
    getProfile(signal).then(setProfile, (error: unknown) => {
      if (signal?.aborted) return
      setProblem(error instanceof ApiError ? error.message : t('Something went wrong. Please try again.'))
    })
  }, [])
  useEffect(() => {
    const request = new AbortController()
    load(request.signal)
    return () => request.abort()
  }, [load])

  if (!profile) {
    if (!problem) return <Loading />
    return (
      <>
        <Notice kind="problem">{problem}</Notice>
        <Button
          className="self-center"
          onClick={() => {
            setProblem('')
            load()
          }}
        >
          {t('Try again')}
        </Button>
      </>
    )
  }
  // In the order of the page.
  const missing = (Object.keys(names) as Missing[]).filter((part) => profile.missing.includes(part))
  const card = { profile, onChange: setProfile }
  return (
    <div className="flex w-full max-w-2xl flex-col gap-6 self-center">
      <div>
        <h1 className="text-4xl">{t('Your profile')}</h1>
        <p className="text-lg text-ink-dim">
          {profile.username}, {profile.age} · {t('Fame {n}', { n: profile.fame })}
        </p>
      </div>
      {missing.length > 0 ? (
        <p className="rounded-2xl border-2 border-sakura-line bg-cream-raised px-4 py-3">
          {t('Still missing: {list}.', { list: list.format(missing.map((part) => names[part])) })}
        </p>
      ) : (
        <Notice kind="good">{t('Your profile is complete.')}</Notice>
      )}
      <PhotosCard {...card} />
      <AboutCard {...card} onEdited={onEdited} />
      <LocationCard {...card} />
      <PreferencesCard {...card} onEdited={onEdited} />
      <MapCard {...card} />
      <AccountCard {...card} onEdited={onEdited} />
      <LoginsCard />
      <BlockedCard />
      <LeaveQuestion unsaved={unsaved} />
    </div>
  )
}
