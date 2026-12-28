import { expect, test } from 'vitest'
import server from '../../../../internal/adapter/photos/edit.go?raw'
import { filters, moved, smallest, svgMatrix, toEdit, untouched } from './edit'

const wide = { width: 800, height: 400 }

test('the filters are the same as on the server', () => {
  const lines = [...server.matchAll(/^\t"(\w+)":\s+\{\{(.*)\}\},$/gm)]
  const theirs = Object.fromEntries(lines.map(([, name, numbers]) => [name, numbers!.split(/[{},\s]+/).map(Number)]))
  const { none, ...ours } = filters
  expect(none).toBeNull()
  expect(ours).toEqual(theirs)
})

test('SVG gets a row of five numbers for each colour', () => {
  expect(svgMatrix(filters.warm)).toBe('1.1 0.05 0 0 0.02 0 1.02 0 0 0.01 0 0 0.85 0 0 0 0 0 1 0')
})

test('an untouched picture is kept whole', () => {
  expect(toEdit(untouched, wide)).toEqual({ turns: 0, x: 0, y: 0, width: 1, height: 1, filter: 'none' })
})

test('the frame has the chosen shape, also after a turn', () => {
  expect(toEdit({ ...untouched, shape: 'square' }, wide)).toMatchObject({ x: 0.25, y: 0, width: 0.5, height: 1 })
  expect(toEdit({ ...untouched, shape: 'square', turns: 1 }, wide)).toMatchObject({ x: 0, y: 0.25, width: 1, height: 0.5 })
  const { width, height } = toEdit({ ...untouched, shape: 'tall', size: 0.5 }, wide)
  expect((width * wide.width) / (height * wide.height)).toBeCloseTo(3 / 4)
})

test('the frame never leaves the picture', () => {
  const edit = toEdit({ ...untouched, size: 0.4, left: 1, top: 1 }, wide)
  expect(edit.x + edit.width).toBeCloseTo(1)
  expect(edit.y + edit.height).toBeCloseTo(1)
})

test('the smallest frame leaves enough pixels', () => {
  expect(smallest({ ...untouched, shape: 'square' }, wide) * 400).toBeCloseTo(101)
  expect(smallest(untouched, { width: 100, height: 100 })).toBeGreaterThan(1)
})

test('moving an item', () => {
  expect(moved(['a', 'b', 'c'], 0, 2)).toEqual(['b', 'c', 'a'])
  expect(moved(['a', 'b', 'c'], 2, 0)).toEqual(['c', 'a', 'b'])
  expect(moved(['a', 'b', 'c'], 1, 1)).toEqual(['a', 'b', 'c'])
})
