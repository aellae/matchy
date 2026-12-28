import { useRef, useState, type DragEvent } from 'react'
import { addPhoto, orderPhotos, photoUrl, removePhoto, setMainPhoto } from '../../api/profile'
import { Button } from '../../components/Button'
import { Card } from '../../components/Card'
import { Notice } from '../../components/Notice'
import { useAction } from '../../forms/useAction'
import { Portrait } from '../../mochi/Mochi'
import { moved } from './edit'
import { PhotoEditor } from './PhotoEditor'
import type { CardProps } from './ProfilePage'
import { t } from '../../i18n/t'

const maxPhotos = 5
const maxBytes = 15 * 1024 * 1024
const kinds = ['image/jpeg', 'image/png', 'image/webp']

export function PhotosCard({ profile, onChange }: CardProps) {
  const input = useRef<HTMLInputElement>(null)
  const { busy, problem, run, setProblem } = useAction()
  const free = maxPhotos - profile.photos.length
  const [editing, setEditing] = useState('')
  /** The picture being dragged, and where it or a file would land. */
  const [dragged, setDragged] = useState(-1)
  const [target, setTarget] = useState(-1)
  const [filesOver, setFilesOver] = useState(false)

  const upload = (files: File[]) =>
    run(async () => {
      if (files.some((file) => !kinds.includes(file.type))) {
        setProblem(t('Use JPEG, PNG or WebP pictures.'))
        return
      }
      if (files.some((file) => file.size > maxBytes)) {
        setProblem(t('Use pictures of at most 15 MB.'))
        return
      }
      // One after the other, so that they keep the order they were chosen in.
      for (const file of files.slice(0, free)) onChange(await addPhoto(file))
      if (files.length > free) setProblem(t('You can have {n} pictures, so we took only the first ones.', { n: maxPhotos }))
    })

  const move = (from: number, to: number) =>
    run(async () => onChange(await orderPhotos(moved(profile.photos, from, to))))

  const hasFiles = (event: DragEvent) => event.dataTransfer.types.includes('Files')
  const endDrag = () => {
    setDragged(-1)
    setTarget(-1)
    setFilesOver(false)
  }

  return (
    <Card
      onDragOver={(event) => {
        if (!hasFiles(event)) return
        // Otherwise the browser would open the file instead of the page.
        event.preventDefault()
        setFilesOver(true)
      }}
      onDragLeave={(event) => {
        if (!event.currentTarget.contains(event.relatedTarget as Node | null)) setFilesOver(false)
      }}
      onDrop={(event) => {
        if (!hasFiles(event)) return
        event.preventDefault()
        const files = [...event.dataTransfer.files]
        endDrag()
        if (free === 0) setProblem(t('You already have {n} pictures. Remove one first.', { n: maxPhotos }))
        else if (files.length > 0) void upload(files)
      }}
    >
      <h2 className="text-2xl">{t('Your pictures')}</h2>
      <p className="text-ink-dim">
        {t('Up to {n}. The first is your profile picture, and you need one to squish someone.', { n: maxPhotos })}
        {profile.photos.length > 1 && ` ${t('Drag them or use the arrows to change the order.')}`}
      </p>
      {problem && <Notice kind="problem">{problem}</Notice>}
      {profile.photos.length === 0 ? (
        <Portrait name="lemon" className="size-32 self-center" />
      ) : (
        <ul className="grid grid-cols-2 gap-4 sm:grid-cols-3">
          {profile.photos.map((id, index) => (
            <li
              key={id}
              draggable={!busy && profile.photos.length > 1}
              onDragStart={(event) => {
                event.dataTransfer.effectAllowed = 'move'
                // Firefox starts dragging only when there is something to carry.
                event.dataTransfer.setData('text/plain', '')
                setDragged(index)
              }}
              onDragEnd={endDrag}
              onDragOver={(event) => {
                if (dragged < 0) return
                event.preventDefault()
                setTarget(index)
              }}
              onDrop={(event) => {
                if (dragged < 0) return
                event.preventDefault()
                if (dragged !== index) void move(dragged, index)
                endDrag()
              }}
              className={`flex flex-col gap-2 rounded-3xl outline-offset-4 ${
                target === index && dragged !== index ? 'outline-3 outline-matcha-deep outline-dashed' : ''
              } ${dragged === index ? 'opacity-60' : ''}`}
            >
              <img
                src={photoUrl(id)}
                draggable={false}
                alt={index === 0 ? t('Your profile picture') : t('Your picture {n}', { n: index + 1 })}
                className={`blob aspect-square w-full object-cover ${index === 0 ? 'border-4 border-matcha-deep' : ''}`}
              />
              {index === 0 ? (
                <p className="flex min-h-11 items-center justify-center text-sm font-bold text-matcha-deep">{t('Profile picture')}</p>
              ) : (
                <Button
                  look="quiet"
                  size="small"
                  busy={busy}
                  aria-label={t('Make picture {n} your profile picture', { n: index + 1 })}
                  onClick={() => void run(async () => onChange(await setMainPhoto(id)))}
                >
                  {t('Put first')}
                </Button>
              )}
              <div className="flex gap-2">
                <Button
                  look="quiet"
                  size="small"
                  className="flex-1"
                  busy={busy}
                  disabled={index === 0}
                  aria-label={t('Move picture {n} earlier', { n: index + 1 })}
                  onClick={() => void move(index, index - 1)}
                >
                  ←
                </Button>
                <Button
                  look="quiet"
                  size="small"
                  className="flex-1"
                  busy={busy}
                  disabled={index === profile.photos.length - 1}
                  aria-label={t('Move picture {n} later', { n: index + 1 })}
                  onClick={() => void move(index, index + 1)}
                >
                  →
                </Button>
              </div>
              <Button
                look="quiet"
                size="small"
                busy={busy}
                aria-label={t('Edit picture {n}', { n: index + 1 })}
                onClick={() => setEditing(id)}
              >
                {t('Edit')}
              </Button>
              <Button
                look="danger"
                size="small"
                busy={busy}
                aria-label={t('Remove picture {n}', { n: index + 1 })}
                onClick={() => void run(async () => onChange(await removePhoto(id)))}
              >
                {t('Remove')}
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
            aria-label={t('Choose pictures')}
            accept={kinds.join(',')}
            multiple
            hidden
            onChange={(event) => {
              const files = [...(event.target.files ?? [])]
              // Otherwise choosing the same file again would do nothing.
              event.target.value = ''
              if (files.length > 0) void upload(files)
            }}
          />
          <div
            className={`flex flex-wrap items-center gap-4 rounded-3xl border-2 border-dashed p-4 ${filesOver ? 'border-matcha-deep' : 'border-ink-dim'}`}
          >
            <Button busy={busy} onClick={() => input.current?.click()}>
              {busy ? t('One moment…') : t('Add pictures')}
            </Button>
            <p className="text-ink-dim">{filesOver ? t('Let go to add them.') : t('or drop them here')}</p>
          </div>
        </>
      )}
      {editing && <PhotoEditor id={editing} onSaved={onChange} onClose={() => setEditing('')} />}
    </Card>
  )
}
