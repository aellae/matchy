/**
 * The world as a square from 0 to 1, as web maps draw it: x goes east from the
 * date line, y goes south from 85 degrees north. At zoom z the square is
 * 256 × 2^z pixels wide and cut into tiles of 256 pixels.
 */
export type Spot = { x: number; y: number }
export type Degrees = { latitude: number; longitude: number }
export type View = { center: Spot; zoom: number }
export type Box = { width: number; height: number }

export const tile = 256
export const zooms = { min: 2, max: 14 }
const furthest = 85.0511

export function toSpot({ latitude, longitude }: Degrees): Spot {
  const angle = (Math.min(Math.max(latitude, -furthest), furthest) * Math.PI) / 180
  return { x: (longitude + 180) / 360, y: (1 - Math.asinh(Math.tan(angle)) / Math.PI) / 2 }
}

export const worldSize = (zoom: number) => tile * 2 ** zoom

/** Sideways the world repeats. Up and down it ends. */
const tidy = ({ x, y }: Spot): Spot => ({ x: x - Math.floor(x), y: Math.min(Math.max(y, 0), 1) })

/** The view after dragging the map by some pixels. */
export const drag = ({ center, zoom }: View, dx: number, dy: number): View => ({
  zoom,
  center: tidy({ x: center.x - dx / worldSize(zoom), y: center.y - dy / worldSize(zoom) }),
})

/** Zooms in or out while the point at this distance from the middle stays where it is. */
export function zoomBy({ center, zoom }: View, steps: number, dx = 0, dy = 0): View {
  const next = Math.min(Math.max(zoom + steps, zooms.min), zooms.max)
  const by = 1 / worldSize(zoom) - 1 / worldSize(next)
  return { zoom: next, center: tidy({ x: center.x + dx * by, y: center.y + dy * by }) }
}

/** Where a spot is in the box, on the copy of the world closest to the middle. */
export function place(spot: Spot, { center, zoom }: View, box: Box) {
  const across = spot.x - center.x
  return {
    left: (across - Math.round(across)) * worldSize(zoom) + box.width / 2,
    top: (spot.y - center.y) * worldSize(zoom) + box.height / 2,
  }
}

/** The tiles that cover the box, and where each goes. */
export function tiles({ center, zoom }: View, box: Box) {
  const count = 2 ** zoom
  const west = center.x * worldSize(zoom) - box.width / 2
  const north = center.y * worldSize(zoom) - box.height / 2
  const found = []
  for (let row = Math.max(Math.floor(north / tile), 0); row < Math.min((north + box.height) / tile, count); row++) {
    for (let column = Math.floor(west / tile); column < (west + box.width) / tile; column++) {
      found.push({
        key: `${zoom}/${column}/${row}`,
        path: `${zoom}/${((column % count) + count) % count}/${row}`,
        left: column * tile - west,
        top: row * tile - north,
      })
    }
  }
  return found
}

export type Group<T> = { items: T[]; spot: Spot }

/**
 * Puts people who would cover each other into one group, shown where its first
 * member is. Two groups are never closer than the given number of pixels.
 */
export function gather<T>(items: readonly T[], spotOf: (item: T) => Spot, zoom: number, pixels = 58): Group<T>[] {
  const groups: Group<T>[] = []
  const near = pixels / worldSize(zoom)
  for (const item of items) {
    const spot = spotOf(item)
    const group = groups.find((g) => Math.hypot(g.spot.x - spot.x, g.spot.y - spot.y) < near)
    if (group) group.items.push(item)
    else groups.push({ items: [item], spot })
  }
  return groups
}
