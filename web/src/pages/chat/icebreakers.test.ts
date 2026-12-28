import { expect, test } from 'vitest'
import { icebreakers } from './icebreakers'

test('ideas are about what both like, and differ between rounds', () => {
  const first = icebreakers('momo', ['tea', 'cats'])
  expect(first).toHaveLength(3)
  for (const idea of first) expect(idea).toMatch(/#(tea|cats)\b/)
  expect(icebreakers('momo', ['tea', 'cats'])).toEqual(first)
  const all = [...first, ...icebreakers('momo', ['tea', 'cats'], 1)]
  expect(new Set(all).size).toBe(6)
})

test('without a common tag there are still three ideas', () => {
  const ideas = icebreakers('momo', [])
  expect(new Set(ideas).size).toBe(3)
  expect(ideas.join()).not.toMatch(/[#{}]/)
})
