import { readFile } from 'node:fs/promises'
import type { Page } from '@playwright/test'
import { expect } from './test.ts'

export const password = 'purple teapot moon'
const mailbox = 'http://localhost:8026/api/v1'

/** A name that no other test, browser or earlier run uses. */
export const newName = () => `momo_${Math.random().toString(36).slice(2, 10)}`

/** Waits for an email with this subject and returns the address of its button. */
export async function linkFromMail(page: Page, email: string, subject: string, skip: string[] = []): Promise<string> {
  let link = ''
  await expect
    .poll(async () => {
      const query = encodeURIComponent(`to:"${email}" subject:"${subject}"`)
      const found = await (await page.request.get(`${mailbox}/search?query=${query}`)).json()
      for (const { ID } of found.messages as { ID: string }[]) {
        const { Text } = await (await page.request.get(`${mailbox}/message/${ID}`)).json()
        const url = /https?:\S+/.exec(Text as string)?.[0] ?? ''
        if (url && !skip.includes(url)) link = url
      }
      return link
    })
    .not.toBe('')
  return link
}

export async function fillRegistration(page: Page, username: string) {
  await page.getByLabel('Username').fill(username)
  await page.getByLabel('Email').fill(`${username}@example.com`)
  await page.getByLabel('First name').fill('Momo')
  await page.getByLabel('Last name').fill('Mochi')
  await page.getByLabel('Date of birth').fill('2000-01-31')
  await page.getByLabel('Password', { exact: true }).fill(password)
}

export async function join(page: Page, username: string) {
  await page.goto('/join')
  await fillRegistration(page, username)
  await page.getByRole('button', { name: 'Join' }).click()
  await expect(page.getByRole('heading', { name: 'Check your inbox' })).toBeVisible()
}

export async function signIn(page: Page, username: string, secret = password) {
  await page.goto('/sign-in')
  await page.getByLabel('Username').fill(username)
  await page.getByLabel('Password', { exact: true }).fill(secret)
  await page.getByRole('main').getByRole('button', { name: 'Sign in' }).click()
}

/** Joins, confirms the address and signs in. */
export async function enter(page: Page, username: string) {
  await join(page, username)
  await page.goto(await linkFromMail(page, `${username}@example.com`, 'Confirm your email address'))
  await page.getByRole('button', { name: 'Confirm my address' }).click()
  await expect(page.getByRole('heading', { name: 'You’re in!' })).toBeVisible()
  await signIn(page, username)
  await expect(page.getByRole('heading', { name: 'Hi, Momo!' })).toBeVisible()
}

/** Fills in the rest of a new profile through the server: other tests cover the forms. */
export async function complete(page: Page, { gender = 'woman', seeks = [] as string[], place = 'florence', picture = true } = {}) {
  const { csrfToken } = await (await page.request.get('/api/session')).json()
  const headers = { 'X-CSRF-Token': csrfToken as string, Origin: 'http://localhost:3142' }
  const [{ id }] = await (await page.request.get(`/api/places?q=${place}`)).json()
  const details = { gender, seeks, bio: 'I paint mochi.', tags: ['tea', 'painting', 'cats'] }
  expect((await page.request.put('/api/profile', { headers, data: details })).ok()).toBe(true)
  expect((await page.request.put('/api/profile/location', { headers, data: { placeId: id } })).ok()).toBe(true)
  if (!picture) return
  const data = await readFile('../art/frames/frame-14.png')
  const sent = await page.request.post('/api/profile/photos', { headers: { ...headers, 'Content-Type': 'image/png' }, data })
  expect(sent.ok()).toBe(true)
}

/** Squishes someone, or takes it back, without the page. */
export async function squish(page: Page, username: string, method: 'PUT' | 'DELETE' = 'PUT') {
  const { csrfToken } = await (await page.request.get('/api/session')).json()
  const headers = { 'X-CSRF-Token': csrfToken as string, Origin: 'http://localhost:3142' }
  expect((await page.request.fetch(`/api/people/${username}/squish`, { method, headers })).ok()).toBe(true)
}
