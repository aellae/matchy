import { useCallback, useEffect, useState } from 'react'
import { ApiError } from '../../api/client'
import { getProfile, type Missing, type OwnProfile } from '../../api/profile'
import { Button } from '../../components/Button'
import { Notice } from '../../components/Notice'
import { Loading } from '../../mochi/Mochi'
import { AboutCard } from './AboutCard'
import { AccountCard } from './AccountCard'
import { BlockedCard } from './BlockedCard'
import { LocationCard } from './LocationCard'
import { LoginsCard } from './LoginsCard'
import { MapCard } from './MapCard'
import { PhotosCard } from './PhotosCard'

/** Each card saves its own part and hands back the profile as the server has it. */
export type CardProps = { profile: OwnProfile; onChange: (profile: OwnProfile) => void }

const names: Record<Missing, string> = {
  gender: 'your gender',
  bio: 'a few words about you',
  tags: 'your interests',
  location: 'where you are',
}
const list = new Intl.ListFormat('en', { type: 'conjunction' })

export function ProfilePage() {
  const [profile, setProfile] = useState<OwnProfile | null>(null)
  const [problem, setProblem] = useState('')

  const load = useCallback((signal?: AbortSignal) => {
    getProfile(signal).then(setProfile, (error: unknown) => {
      if (signal?.aborted) return
      setProblem(error instanceof ApiError ? error.message : 'Something went wrong. Please try again.')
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
          Try again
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
        <h1 className="text-4xl">Your profile</h1>
        <p className="text-lg text-rice-dim">
          {profile.username}, {profile.age} · Fame {profile.fame}
        </p>
      </div>
      {missing.length > 0 ? (
        <p className="rounded-2xl border-2 border-sakura bg-night-raised px-4 py-3">
          Still missing: {list.format(missing.map((part) => names[part]))}.
        </p>
      ) : (
        <Notice kind="good">Your profile is complete.</Notice>
      )}
      <PhotosCard {...card} />
      <AboutCard {...card} />
      <LocationCard {...card} />
      <MapCard {...card} />
      <AccountCard {...card} />
      <LoginsCard />
      <BlockedCard />
    </div>
  )
}
