import { expect, test } from 'vitest'
import { drag, gather, place, tiles, toSpot, zoomBy } from './mercator'

const florence = toSpot({ latitude: 43.7696, longitude: 11.2558 })
const box = { width: 600, height: 400 }
const view = { center: florence, zoom: 10 }

test('degrees become the tile that OpenStreetMap numbers the same way', () => {
  expect(toSpot({ latitude: 0, longitude: 0 })).toEqual({ x: 0.5, y: 0.5 })
  expect([Math.floor(florence.x * 2 ** 10), Math.floor(florence.y * 2 ** 10)]).toEqual([544, 373])
  expect(toSpot({ latitude: 90, longitude: 180 }).y).toBeCloseTo(0)
})

test('the middle of the view is in the middle of the box', () => {
  expect(place(florence, view, box)).toEqual({ left: 300, top: 200 })
  const { left, top } = place(florence, drag(view, 40, -30), box)
  expect(left).toBeCloseTo(340)
  expect(top).toBeCloseTo(170)
})

test('zooming keeps the point under the pointer', () => {
  const pointed = { x: florence.x + 100 / (256 * 2 ** 10), y: florence.y + 50 / (256 * 2 ** 10) }
  const { left, top } = place(pointed, zoomBy(view, 2, 100, 50), box)
  expect(left).toBeCloseTo(400)
  expect(top).toBeCloseTo(250)
  expect(zoomBy({ ...view, zoom: 14 }, 1)).toMatchObject({ zoom: 14 })
})

test('the tiles cover the box, also across the date line and at the poles', () => {
  for (const center of [florence, { x: 0.001, y: 0.5 }, { x: 0.5, y: 0 }]) {
    const all = tiles({ center, zoom: 3 }, box)
    expect(Math.min(...all.map((t) => t.left))).toBeLessThanOrEqual(0)
    expect(Math.max(...all.map((t) => t.left)) + 256).toBeGreaterThanOrEqual(600)
    for (const { path } of all) for (const n of path.split('/').map(Number)) expect(n >= 0 && n < 8).toBe(true)
  }
})

test('people close together share a group until the map is large enough', () => {
  const people = [florence, { x: florence.x + 2e-5, y: florence.y }, { x: 0.1, y: 0.1 }]
  expect(gather(people, (p) => p, 5).map((g) => g.items.length)).toEqual([2, 1])
  expect(gather(people, (p) => p, 14)).toHaveLength(3)
})
