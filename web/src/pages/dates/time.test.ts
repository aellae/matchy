import { expect, test } from 'vitest'
import { clock, there, zones } from './time'

test('shows the clock of the place, also across summer time', () => {
  expect(clock('2027-01-05T18:30:00Z', 'Europe/Rome')).toBe('2027-01-05T19:30')
  expect(clock('2027-07-05T18:30:00Z', 'Europe/Rome')).toBe('2027-07-05T20:30')
  expect(clock('2027-01-05T18:30:00Z', 'Asia/Tokyo')).toBe('2027-01-06T03:30')
  expect(there('2027-01-05T18:30:00Z', 'Europe/Rome')).toContain('Tuesday, January 5, 2027')
})

test('an unknown time zone never breaks the page', () => {
  expect(there('2027-01-05T18:30:00Z', 'Mars/Base')).toMatch(/UTC$/)
  expect(zones('Mars/Base', 'Europe/Rome').filter((zone) => zone === 'Europe/Rome')).toHaveLength(1)
})
