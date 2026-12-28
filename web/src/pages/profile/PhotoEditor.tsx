import { useId, useRef, useState, type PointerEvent } from 'react'
import { editPhoto, photoUrl, type OwnProfile } from '../../api/profile'
import { Button } from '../../components/Button'
import { Choices } from '../../components/Choices'
import { Dialog } from '../../components/Dialog'
import { Notice } from '../../components/Notice'
import { useAction } from '../../forms/useAction'
import { filters, smallest, svgMatrix, toEdit, turned, untouched, type Draft, type Filter, type Shape, type Size } from './edit'
import { t } from '../../i18n/t'

const shapes: { value: Shape; label: string }[] = [
  { value: 'whole', label: t('Original') },
  { value: 'square', label: t('Square') },
  { value: 'tall', label: t('Tall') },
  { value: 'wide', label: t('Wide') },
]
const looks: { value: Filter; label: string }[] = [
  { value: 'none', label: t('None') },
  { value: 'mono', label: t('Black and white') },
  { value: 'warm', label: t('Warm') },
  { value: 'cool', label: t('Cool') },
  { value: 'bright', label: t('Bright') },
  { value: 'faded', label: t('Faded') },
]
const share = (value: number) => `${value * 100}%`
const clamp = (value: number) => Math.min(Math.max(value, 0), 1)

type Props = { id: string; onSaved: (profile: OwnProfile) => void; onClose: () => void }

/**
 * Turns, crops and filters one picture. Here it is only a preview: the server
 * gets the numbers and makes the picture.
 */
export function PhotoEditor({ id, onSaved, onClose }: Props) {
  const [draft, setDraft] = useState(untouched)
  const [original, setOriginal] = useState<Size | null>(null)
  const { busy, problem, run, setProblem } = useAction()
  const filterId = useId()
  const change = (part: Partial<Draft>) => setDraft((now) => ({ ...now, ...part }))

  const least = original ? smallest(draft, original) : 0
  const tooSmall = least > 1
  const size = Math.max(draft.size, Math.min(least, 1))
  const edit = original && toEdit({ ...draft, size }, original)
  const matrix = filters[draft.filter]

  return (
    <Dialog title={t('Edit picture')} onClose={onClose}>
      {problem && <Notice kind="problem">{problem}</Notice>}
      <svg width="0" height="0" className="absolute" aria-hidden="true">
        {matrix && (
          <filter id={filterId} colorInterpolationFilters="sRGB">
            <feColorMatrix type="matrix" values={svgMatrix(matrix)} />
          </filter>
        )}
      </svg>
      <Stage
        id={id}
        original={original}
        turns={draft.turns}
        filter={matrix ? `url("#${filterId}")` : 'none'}
        edit={edit}
        onSize={setOriginal}
        onProblem={() => setProblem(t('We can’t show this picture. Load the page again.'))}
        onMove={(x, y) =>
          setDraft((now) => ({ ...now, left: clamp(now.left + x), top: clamp(now.top + y) }))
        }
      />
      <div className="flex flex-wrap gap-3">
        <Button look="quiet" size="small" onClick={() => change({ turns: (draft.turns + 3) % 4 })}>
          {t('Turn left')}
        </Button>
        <Button look="quiet" size="small" onClick={() => change({ turns: (draft.turns + 1) % 4 })}>
          {t('Turn right')}
        </Button>
      </div>
      <div onChange={(event) => change({ shape: (event.target as HTMLInputElement).value as Shape })}>
        <Choices legend={t('Shape')} name="shape" type="radio" options={shapes} chosen={[draft.shape]} />
      </div>
      <div className="flex flex-col gap-2">
        <Slider label={t('Frame size')} value={size} min={Math.min(least, 1)} onChange={(value) => change({ size: value })} />
        <Slider
          label={t('Left to right')}
          value={draft.left}
          disabled={!edit || edit.width > 0.999}
          onChange={(left) => change({ left })}
        />
        <Slider
          label={t('Top to bottom')}
          value={draft.top}
          disabled={!edit || edit.height > 0.999}
          onChange={(top) => change({ top })}
        />
      </div>
      <div onChange={(event) => change({ filter: (event.target as HTMLInputElement).value as Filter })}>
        <Choices legend={t('Filter')} name="filter" type="radio" options={looks} chosen={[draft.filter]} />
      </div>
      {tooSmall && <Notice kind="problem">{t('This picture is too small for this shape. Choose another one.')}</Notice>}
      <p className="text-ink-dim">{t('Saving replaces the picture. What you cut away is deleted.')}</p>
      <div className="flex flex-wrap gap-3">
        <Button
          busy={busy}
          disabled={!edit || tooSmall}
          onClick={() =>
            void run(async () => {
              if (!edit) return
              onSaved(await editPhoto(id, edit))
              onClose()
            })
          }
        >
          {busy ? t('One moment…') : t('Save picture')}
        </Button>
        <Button look="quiet" onClick={onClose}>
          {t('Cancel')}
        </Button>
      </div>
    </Dialog>
  )
}

type StageProps = {
  id: string
  original: Size | null
  turns: number
  filter: string
  edit: ReturnType<typeof toEdit> | null
  onSize: (size: Size) => void
  onProblem: () => void
  /** How far the frame was dragged, as shares of the room it has. */
  onMove: (x: number, y: number) => void
}

/** The picture with the frame on it. Dragging moves the frame; the sliders do the same. */
function Stage({ id, original, turns, filter, edit, onSize, onProblem, onMove }: StageProps) {
  const last = useRef<{ x: number; y: number } | null>(null)
  const shown = turned(original ?? { width: 1, height: 1 }, turns)
  const ratio = shown.width / shown.height
  const sideways = turns % 2 === 1

  const drag = (event: PointerEvent<HTMLDivElement>) => {
    if (!last.current || !edit) return
    const box = event.currentTarget.getBoundingClientRect()
    const move = (distance: number, length: number, taken: number) =>
      taken > 0.999 ? 0 : distance / (length * (1 - taken))
    onMove(
      move(event.clientX - last.current.x, box.width, edit.width),
      move(event.clientY - last.current.y, box.height, edit.height),
    )
    last.current = { x: event.clientX, y: event.clientY }
  }
  const stop = () => {
    last.current = null
  }

  return (
    <div
      data-testid="stage"
      className="relative cursor-move touch-none self-center overflow-hidden select-none"
      style={{ width: `min(100%, ${45 * ratio}vh)`, aspectRatio: ratio }}
      onPointerDown={(event) => {
        event.currentTarget.setPointerCapture(event.pointerId)
        last.current = { x: event.clientX, y: event.clientY }
      }}
      onPointerMove={drag}
      onPointerUp={stop}
      onPointerCancel={stop}
    >
      <img
        src={photoUrl(id)}
        alt={t('Preview')}
        draggable={false}
        onLoad={({ currentTarget: { naturalWidth: width, naturalHeight: height } }) => onSize({ width, height })}
        onError={onProblem}
        className="absolute top-1/2 left-1/2 max-w-none"
        style={{
          // Lying on its side, the picture is as wide as the stage is high.
          width: share(sideways ? 1 / ratio : 1),
          height: share(sideways ? ratio : 1),
          transform: `translate(-50%, -50%) rotate(${turns * 90}deg)`,
          filter,
        }}
      />
      {edit && (
        <div
          className="absolute border-3 border-matcha outline-[100vmax] outline-ink/70 outline-solid"
          style={{ left: share(edit.x), top: share(edit.y), width: share(edit.width), height: share(edit.height) }}
        />
      )}
    </div>
  )
}

type SliderProps = { label: string; value: number; min?: number; disabled?: boolean; onChange: (value: number) => void }

function Slider({ label, value, min = 0, disabled, onChange }: SliderProps) {
  return (
    <label className="flex min-h-11 flex-wrap items-center gap-x-3 font-bold has-disabled:opacity-60">
      <span className="w-32">{label}</span>
      <input
        type="range"
        min={min}
        max={1}
        step="any"
        value={value}
        disabled={disabled}
        onChange={(event) => onChange(event.target.valueAsNumber)}
        onKeyDown={(event) => {
          // Without steps, browsers disagree about how far an arrow key goes.
          const by = { ArrowLeft: -0.05, ArrowDown: -0.05, ArrowRight: 0.05, ArrowUp: 0.05 }[event.key]
          if (!by) return
          event.preventDefault()
          onChange(Math.min(Math.max(value + by, min), 1))
        }}
        className="h-11 min-w-40 flex-1 accent-matcha-deep"
      />
    </label>
  )
}
