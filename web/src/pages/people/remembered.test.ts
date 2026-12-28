import { expect, test } from 'vitest'
import { none } from './preferences'
import { amend, recall, remember } from './remembered'

const list = { found: { people: [], total: 0 } as never, preferences: none, open: false, y: 0 }

test('keeps a list and its changes', () => {
  amend('a', { y: 5 })
  expect(recall('a'), 'nothing to change yet').toBeUndefined()
  remember('a', { ...list })
  amend('a', { y: 120 })
  expect(recall('a')).toMatchObject({ y: 120, open: false })
})

test('forgets the oldest lists', () => {
  for (let i = 0; i < 11; i++) remember(`list ${i}`, { ...list })
  expect(recall('list 0')).toBeUndefined()
  expect(recall('list 1')).toBeDefined()
  expect(recall('list 10')).toBeDefined()
})
