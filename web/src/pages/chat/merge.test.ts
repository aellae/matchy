import { expect, test } from 'vitest'
import { merge } from './merge'

test('a message that arrives twice or late appears once and in order', () => {
  const m = (id: number) => ({ id, mine: false, text: `m${id}`, at: '' })
  expect(merge([m(3), m(5)], [m(5), m(4)], []).map(({ id }) => id)).toEqual([3, 4, 5])
})
