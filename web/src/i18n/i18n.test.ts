import { expect, test } from 'vitest'
import { italian } from './italian'
import { pickLanguage } from './language'
import { rich, t, translate, type Text } from './t'

test('a choice comes before the languages of the browser', () => {
  expect(pickLanguage('', ['en-US'])).toBe('en')
  expect(pickLanguage('', ['fr', 'IT-it', 'en'])).toBe('it')
  expect(pickLanguage('', ['tlh'])).toBe('en')
  expect(pickLanguage('a=b; matchy_language=en', ['it'])).toBe('en')
  expect(pickLanguage('matchy_language=toString', ['it'])).toBe('it')
})

test('values are only text, also when they look like a hole', () => {
  expect(translate('it', '{name} is typing…', { name: '{name}' })).toBe('{name} sta scrivendo…')
  expect(t('{n} people', { n: 3 })).toBe('3 people')
  expect(rich('To squish someone, {link} first.', { link: 'x' })).toHaveLength(3)
})

test('every translation keeps the values of the original', () => {
  const holes = (text: string) => (text.match(/\{\w+\}/g) ?? []).toSorted()
  for (const text of Object.keys(italian) as Text[]) expect(holes(italian[text]), text).toEqual(holes(text))
})

test('no translation is left over', () => {
  const files = import.meta.glob<string>(['../**/*.{ts,tsx}', '!./*', '!../**/*.test.*'], { eager: true, query: '?raw', import: 'default' })
  const code = Object.values(files).join('\n') + "t('Language')"
  expect(Object.keys(italian).filter((text) => !code.includes(`'${text}'`))).toEqual([])
})
