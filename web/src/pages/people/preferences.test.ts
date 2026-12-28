import { expect, test } from 'vitest'
import type { Preferences } from '../../api/profile'
import { hasAny, none, withPreferences } from './preferences'

const saved: Preferences = { minAge: 25, maxAge: 35, maxKm: 50 }
const asked = (query: string, preferences = saved) => String(withPreferences(new URLSearchParams(query), preferences))

test('the saved preferences fill in what the address leaves out', () => {
  expect(asked('sort=age')).toBe('sort=age&minAge=25&maxAge=35&maxKm=50')
  expect(asked('maxKm=10')).toBe('maxKm=10&minAge=25&maxAge=35')
  expect(asked('sort=age', { ...none, maxAge: 40 })).toBe('sort=age&maxAge=40')
  expect(asked('', none)).toBe('')
})

test('an empty value in the address means no limit', () => {
  expect(asked('maxKm=&minAge=&maxAge=')).toBe('maxKm=&minAge=&maxAge=')
})

test('ages from the address and saved ages never mix', () => {
  expect(asked('minAge=50')).toBe('minAge=50&maxKm=50')
})

test('knows whether anything is saved', () => {
  expect(hasAny(none)).toBe(false)
  expect(hasAny(saved)).toBe(true)
})
