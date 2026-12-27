import { useRef } from 'react'
import { addPhoto, photoUrl, removePhoto, setMainPhoto } from '../../api/profile'
import { Button } from '../../components/Button'
import { Card } from '../../components/Card'
import { Notice } from '../../components/Notice'
import { useAction } from '../../forms/useAction'
import { Portrait } from '../../mochi/Mochi'
import type { CardProps } from './ProfilePage'

const maxPhotos = 5
const maxBytes = 15 * 1024 * 1024

export function PhotosCard({ profile, onChange }: CardProps) {
  const input = useRef<HTMLInputElement>(null)
  const { busy, problem, run, setProblem } = useAction()
  const free = maxPhotos - profile.photos.length

  const upload = (files: File[]) =>
    run(async () => {
      if (files.some((file) => file.size > maxBytes)) {
        setProblem('Use pictures of at most 15 MB.')
        return
      }
      // One after the other, so that they keep the order they were chosen in.
      for (const file of files.slice(0, free)) onChange(await addPhoto(file))
      if (files.length > free) setProblem(`You can have ${maxPhotos} pictures, so we took only the first ones.`)
    })

  return (
    <Card>
      <h2 className="text-2xl">Your pictures</h2>
      <p className="text-rice-dim">
        Up to {maxPhotos}. The first is your profile picture, and you need one to squish someone.
      </p>
      {problem && <Notice kind="problem">{problem}</Notice>}
      {profile.photos.length === 0 ? (
        <Portrait name="lemon" className="size-32 self-center" />
      ) : (
        <ul className="grid grid-cols-2 gap-4 sm:grid-cols-3">
          {profile.photos.map((id, index) => (
            <li key={id} className="flex flex-col gap-2">
              <img
                src={photoUrl(id)}
                alt={index === 0 ? 'Your profile picture' : `Your picture ${index + 1}`}
                className={`blob aspect-square w-full object-cover ${index === 0 ? 'border-4 border-matcha' : ''}`}
              />
              {index === 0 ? (
                <p className="flex min-h-11 items-center justify-center text-sm font-bold text-matcha">Profile picture</p>
              ) : (
                <Button
                  look="quiet"
                  size="small"
                  busy={busy}
                  aria-label={`Make picture ${index + 1} your profile picture`}
                  onClick={() => void run(async () => onChange(await setMainPhoto(id)))}
                >
                  Put first
                </Button>
              )}
              <Button
                look="danger"
                size="small"
                busy={busy}
                aria-label={`Remove picture ${index + 1}`}
                onClick={() => void run(async () => onChange(await removePhoto(id)))}
              >
                Remove
              </Button>
            </li>
          ))}
        </ul>
      )}
      {free > 0 && (
        <>
          <input
            ref={input}
            type="file"
            aria-label="Choose pictures"
            accept="image/jpeg,image/png,image/webp"
            multiple
            hidden
            onChange={(event) => {
              const files = [...(event.target.files ?? [])]
              // Otherwise choosing the same file again would do nothing.
              event.target.value = ''
              if (files.length > 0) void upload(files)
            }}
          />
          <Button busy={busy} className="self-start" onClick={() => input.current?.click()}>
            {busy ? 'One moment…' : 'Add pictures'}
          </Button>
        </>
      )}
    </Card>
  )
}
