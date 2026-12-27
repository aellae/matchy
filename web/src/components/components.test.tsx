import { fireEvent, render, screen } from '@testing-library/react'
import { expect, test, vi } from 'vitest'
import { Loading, Mochi, Portrait, portraits, poses } from '../mochi/Mochi'
import { Story } from '../mochi/Story'
import { Button } from './Button'
import { Field } from './Field'
import { Notice } from './Notice'

test('a field reads out its label, hint and error', () => {
  render(<Field label="Email" hint="Only you can see it." error="Missing." />)
  const input = screen.getByRole('textbox', { name: 'Email' })
  expect(input).toBeInvalid()
  expect(input).toHaveAccessibleDescription('Only you can see it. Missing.')
})

test('a field without an error is not marked invalid', () => {
  render(<Field label="Email" />)
  expect(screen.getByRole('textbox')).toBeValid()
  expect(screen.getByRole('textbox')).not.toHaveAttribute('aria-describedby')
})

test('a busy button refuses more clicks', () => {
  const onClick = vi.fn()
  render(<Button busy onClick={onClick}>Save</Button>)
  fireEvent.click(screen.getByRole('button', { name: 'Save' }))
  expect(onClick).not.toHaveBeenCalled()
})

test('a button does not send a form unless asked to', () => {
  render(<Button>Cancel</Button>)
  expect(screen.getByRole('button')).toHaveAttribute('type', 'button')
})

test('problems interrupt a screen reader, good news waits', () => {
  render(<><Notice kind="problem">Oh no</Notice><Notice kind="good">Saved</Notice></>)
  expect(screen.getByRole('alert')).toHaveTextContent('Oh no')
  expect(screen.getByRole('status')).toHaveTextContent('Saved')
})

test('every pose has a picture for both mochi', () => {
  const { container } = render(<>{poses.flatMap((pose) => [<Mochi key={`y${pose}`} who="you" pose={pose} />, <Mochi key={`t${pose}`} who="them" pose={pose} />])}</>)
  const sources = [...container.querySelectorAll('img')].map((img) => img.getAttribute('src'))
  expect(sources.every(Boolean)).toBe(true)
  expect(new Set(sources).size).toBe(poses.length * 2)
})

test('every portrait has its own picture', () => {
  const { container } = render(<>{portraits.map((name) => <Portrait key={name} name={name} />)}</>)
  const sources = [...container.querySelectorAll('img')].map((img) => img.getAttribute('src'))
  expect(sources.every(Boolean)).toBe(true)
  expect(new Set(sources).size).toBe(portraits.length)
})

test('loading is also said in words', () => {
  render(<Loading />)
  expect(screen.getByRole('status')).toHaveTextContent('Loading…')
})

const motion = (reduced: boolean) =>
  vi.stubGlobal('matchMedia', () => ({ matches: reduced, addEventListener: () => {}, removeEventListener: () => {} }))

test('the story ends after its last frame', () => {
  motion(false)
  const onEnd = vi.fn()
  const { container } = render(<Story direction="forwards" onEnd={onEnd} />)
  expect(onEnd).not.toHaveBeenCalled()
  // jsdom has no animations, so React listens for the older event name there.
  fireEvent(container.querySelector('img')!, new Event('webkitAnimationEnd', { bubbles: true }))
  expect(onEnd).toHaveBeenCalledOnce()
})

test('with less motion the story is a still heart and ends at once', () => {
  motion(true)
  const onEnd = vi.fn()
  const { container } = render(<Story direction="forwards" onEnd={onEnd} />)
  expect(container.querySelector('.story')).toBeNull()
  expect(onEnd).toHaveBeenCalledOnce()
})
