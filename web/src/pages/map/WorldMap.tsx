import { useEffect, useMemo, useRef, useState, type KeyboardEvent, type PointerEvent } from 'react'
import { useNavigate } from 'react-router'
import type { Mapped, PeopleMap } from '../../api/people'
import { Avatar } from '../../components/Avatar'
import { Button } from '../../components/Button'
import { drag, gather, place, tile, tiles, toSpot, zoomBy, zooms, type Box, type View } from './mercator'
import { t } from '../../i18n/t'

type Props = { home: PeopleMap['home']; people: Mapped[]; onGroup: (people: Mapped[]) => void }

/** A map without a library: tiles from OpenStreetMap, moved by dragging, buttons or keys. */
export function WorldMap({ home, people, onGroup }: Props) {
  const navigate = useNavigate()
  const start = useMemo<View>(() => ({ center: toSpot(home), zoom: 6 }), [home])
  const [view, setView] = useState(start)
  const [box, setBox] = useState<Box>({ width: 0, height: 0 })
  const frame = useRef<HTMLDivElement>(null)
  /** The pointer that drags, and whether it went far enough not to be a click. */
  const hold = useRef<{ x: number; y: number; moved: boolean } | null>(null)
  const dragged = useRef(false)

  useEffect(() => {
    const element = frame.current
    if (!element) return
    const watcher = new ResizeObserver(() => setBox({ width: element.clientWidth, height: element.clientHeight }))
    watcher.observe(element)
    // Pinching a trackpad arrives as a wheel with Ctrl. A plain wheel keeps scrolling the page.
    const wheel = (event: WheelEvent) => {
      if (!event.ctrlKey && !event.metaKey) return
      event.preventDefault()
      const { left, top, width, height } = element.getBoundingClientRect()
      const now = performance.now()
      if (now - last < 200 || event.deltaY === 0) return
      last = now
      setView((v) => zoomBy(v, event.deltaY < 0 ? 1 : -1, event.clientX - left - width / 2, event.clientY - top - height / 2))
    }
    let last = 0
    // React listens to wheels in a way that can't stop the browser from zooming the page.
    element.addEventListener('wheel', wheel, { passive: false })
    return () => {
      watcher.disconnect()
      element.removeEventListener('wheel', wheel)
    }
  }, [])

  const groups = useMemo(() => gather(people, toSpot, view.zoom), [people, view.zoom])

  const move = (event: PointerEvent<HTMLDivElement>) => {
    const from = hold.current
    if (!from) return
    const dx = event.clientX - from.x
    const dy = event.clientY - from.y
    if (!from.moved && Math.hypot(dx, dy) < 5) return
    // Not before it moves: a captured pointer would never click a person.
    if (!from.moved) event.currentTarget.setPointerCapture(event.pointerId)
    hold.current = { x: event.clientX, y: event.clientY, moved: true }
    setView((v) => drag(v, dx, dy))
  }
  const release = () => {
    dragged.current = hold.current?.moved ?? false
    hold.current = null
  }
  const key = (event: KeyboardEvent) => {
    if (event.target !== event.currentTarget) return
    const step = { ArrowLeft: [80, 0], ArrowRight: [-80, 0], ArrowUp: [0, 80], ArrowDown: [0, -80] }[event.key]
    const zoom = { '+': 1, '=': 1, '-': -1 }[event.key]
    if (!step && !zoom) return
    event.preventDefault()
    setView((v) => (step ? drag(v, step[0]!, step[1]!) : zoomBy(v, zoom!)))
  }
  const open = (all: Mapped[], left: number, top: number) => {
    // The end of a drag that started on a person is not a click.
    if (dragged.current) {
      dragged.current = false
      return
    }
    if (all.length === 1) void navigate(`/people/${all[0]!.username}`)
    else if (view.zoom < zooms.max) {
      onGroup([])
      setView((v) => zoomBy(drag(v, box.width / 2 - left, box.height / 2 - top), 2))
    } else onGroup(all)
  }

  return (
    <div className="flex flex-col gap-3">
      <div
        ref={frame}
        role="application"
        aria-label={t('Map of people. Arrow keys move it, plus and minus zoom.')}
        tabIndex={0}
        className="relative h-[60vh] min-h-80 cursor-grab touch-none overflow-hidden rounded-3xl bg-night-high select-none active:cursor-grabbing"
        onKeyDown={key}
        onPointerDown={(event) => {
          dragged.current = false
          if (event.isPrimary && event.button === 0) hold.current = { x: event.clientX, y: event.clientY, moved: false }
        }}
        onPointerMove={move}
        onPointerUp={release}
        onPointerCancel={release}
      >
        {box.width > 0 &&
          tiles(view, box).map(({ key, path, left, top }) => (
            <img
              key={key}
              src={`https://tile.openstreetmap.org/${path}.png`}
              alt=""
              // OpenStreetMap asks to see which site uses its tiles. It gets our address without the page.
              referrerPolicy="origin"
              draggable={false}
              width={tile}
              height={tile}
              // Turned dark: OpenStreetMap only paints by day.
              className="absolute top-0 left-0 max-w-none brightness-75 hue-rotate-180 invert"
              // Whole pixels, or a thin line shows between the tiles.
              style={{ transform: `translate(${Math.round(left)}px, ${Math.round(top)}px)` }}
            />
          ))}
        {box.width > 0 &&
          groups.map(({ items, spot }) => {
            const { left, top } = place(spot, view, box)
            if (left < -40 || top < -40 || left > box.width + 40 || top > box.height + 40) return null
            const [first] = items
            return (
              <button
                key={first!.username}
                type="button"
                aria-label={items.length === 1 ? `${first!.firstName}, ${first!.age}, ${first!.place}` : t('{n} people', { n: items.length })}
                className="absolute top-0 left-0 cursor-pointer rounded-3xl"
                style={{ transform: `translate(${left}px, ${top}px) translate(-50%, -50%)` }}
                onClick={() => open(items, left, top)}
              >
                {items.length === 1 ? (
                  <span className="blob block border-3 border-sakura bg-night-high">
                    <Avatar username={first!.username} photo={first!.photo} className="pointer-events-none size-12" />
                  </span>
                ) : (
                  <span className="blob grid size-12 place-items-center bg-sakura text-lg font-extrabold text-night">
                    {items.length}
                  </span>
                )}
              </button>
            )
          })}
        <p className="absolute right-0 bottom-0 rounded-tl-xl bg-night-raised px-3 py-1 text-xs">
          ©{' '}
          <a href="https://www.openstreetmap.org/copyright" target="_blank" rel="noreferrer" className="underline">
            {t('OpenStreetMap contributors')}
          </a>
        </p>
      </div>
      <div className="flex flex-wrap gap-3">
        <Button look="quiet" size="small" disabled={view.zoom === zooms.max} onClick={() => setView((v) => zoomBy(v, 1))}>
          {t('Zoom in')}
        </Button>
        <Button look="quiet" size="small" disabled={view.zoom === zooms.min} onClick={() => setView((v) => zoomBy(v, -1))}>
          {t('Zoom out')}
        </Button>
        <Button look="quiet" size="small" onClick={() => setView(start)}>
          {t('Back to my area')}
        </Button>
      </div>
    </div>
  )
}
