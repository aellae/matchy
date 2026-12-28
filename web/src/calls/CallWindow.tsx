import { useEffect, useRef, useState } from 'react'
import { Avatar } from '../components/Avatar'
import { Button } from '../components/Button'
import { Dialog } from '../components/Dialog'
import stitches from '../mochi/assets/heart-stitched.png'
import type { Call, CallEngine } from './engine'

const Warning = ({ name }: { name: string }) => (
  <p className="text-rice-dim">
    A call goes straight from your browser to {name}’s. For that, each of you can see the other’s internet address (IP),
    which can reveal roughly where you are. Nothing is recorded.
  </p>
)

export function CallWindow({ call, engine }: { call: Call; engine: CallEngine }) {
  const { phase, who, video } = call
  const name = who.firstName

  if (phase === 'asking')
    return (
      <Dialog title={`Call ${name}?`} onClose={() => engine.close()}>
        <Warning name={name} />
        <div className="flex flex-wrap gap-3">
          <Button onClick={() => void engine.ring(true)}>Video call</Button>
          <Button onClick={() => void engine.ring(false)}>Audio call</Button>
          <Button look="quiet" onClick={() => engine.close()}>
            Cancel
          </Button>
        </div>
      </Dialog>
    )
  if (phase === 'incoming')
    return (
      <Dialog title={`${name} is calling`} onClose={() => engine.decline()}>
        <Avatar username={who.username} photo={who.photo} className="size-28 self-center" />
        <p>{video ? 'A video call.' : 'An audio call.'}</p>
        <Warning name={name} />
        <div className="flex flex-wrap gap-3">
          <Button onClick={() => void engine.accept(video)}>{video ? 'Answer with video' : 'Answer'}</Button>
          {video && (
            <Button look="quiet" onClick={() => void engine.accept(false)}>
              Answer without camera
            </Button>
          )}
          <Button look="danger" onClick={() => engine.decline()}>
            Decline
          </Button>
        </div>
      </Dialog>
    )
  if (phase === 'over')
    return (
      <Dialog title={`Call with ${name}`} onClose={() => engine.close()}>
        <p role="status">{call.note}</p>
        <Button className="self-start" onClick={() => engine.close()}>
          Close
        </Button>
      </Dialog>
    )
  return <Talk call={call} engine={engine} />
}

/** Stays in a corner of every page, so that the site can be used meanwhile. */
function Talk({ call, engine }: { call: Call; engine: CallEngine }) {
  const { phase, who, mine, theirs, muted, hidden } = call
  const camera = !!mine?.getVideoTracks().length
  return (
    <section
      aria-label={`Call with ${who.firstName}`}
      className="fixed inset-x-3 bottom-3 z-20 flex max-h-[calc(100dvh-1.5rem)] flex-col gap-3 overflow-y-auto rounded-3xl border-2 border-sakura bg-night-high p-4 sm:left-auto sm:w-96"
    >
      <div className="flex items-center gap-3">
        <Avatar username={who.username} photo={who.photo} className="size-12 shrink-0" />
        <div className="min-w-0 flex-1">
          <h2 className="truncate text-xl">{who.firstName}</h2>
          <p role="status" className="text-sm text-rice-dim">
            {{ ringing: 'Ringing…', joining: 'Connecting…', talking: 'You are talking' }[phase as 'ringing' | 'joining' | 'talking']}
          </p>
        </div>
        {call.since ? <Clock since={call.since} /> : <img src={stitches} alt="" className="size-9 shrink-0" />}
      </div>
      {/* You on the left, the other on the right, as everywhere. */}
      <div className={call.video ? 'grid grid-cols-[1fr_2fr] items-end gap-3' : 'hidden'}>
        {camera ? <Video stream={mine} label="You" muted hidden={hidden} /> : <span />}
        <Video stream={theirs} label={who.firstName} />
      </div>
      {!call.video && theirs && <Sound stream={theirs} />}
      <div className="flex flex-wrap gap-2">
        <Button look="quiet" size="small" aria-pressed={muted} onClick={() => engine.mute()}>
          {muted ? 'Turn microphone on' : 'Turn microphone off'}
        </Button>
        {camera && (
          <Button look="quiet" size="small" aria-pressed={hidden} onClick={() => engine.hide()}>
            {hidden ? 'Turn camera on' : 'Turn camera off'}
          </Button>
        )}
        <Button look="danger" size="small" onClick={() => engine.hangUp()}>
          Hang up
        </Button>
      </div>
    </section>
  )
}

type VideoProps = { stream?: MediaStream; label: string; muted?: boolean; hidden?: boolean }

function Video({ stream, label, muted = false, hidden = false }: VideoProps) {
  const ref = useRef<HTMLVideoElement>(null)
  useEffect(() => {
    if (ref.current) ref.current.srcObject = stream ?? null
  }, [stream])
  return (
    <video
      ref={ref}
      aria-label={label}
      autoPlay
      playsInline
      muted={muted}
      className={`blob aspect-[3/4] w-full bg-night object-cover ${hidden ? 'opacity-30' : ''}`}
    />
  )
}

function Sound({ stream }: { stream: MediaStream }) {
  const ref = useRef<HTMLAudioElement>(null)
  useEffect(() => {
    if (ref.current) ref.current.srcObject = stream
  }, [stream])
  return <audio ref={ref} autoPlay />
}

function Clock({ since }: { since: number }) {
  const [now, setNow] = useState(since)
  useEffect(() => {
    const timer = setInterval(() => setNow(Date.now()), 1000)
    return () => clearInterval(timer)
  }, [])
  const seconds = Math.max(0, Math.floor((now - since) / 1000))
  return (
    <span className="shrink-0 font-bold tabular-nums">
      {Math.floor(seconds / 60)}:{String(seconds % 60).padStart(2, '0')}
    </span>
  )
}
