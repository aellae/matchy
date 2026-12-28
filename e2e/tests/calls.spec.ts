import type { Page } from '@playwright/test'
import { complete, enter, newName, squish } from './people.ts'
import { expect, expectFrame, test } from './test.ts'

async function match(page: Page, other: Page) {
  const [me, them] = [newName(), newName()]
  await Promise.all([enter(page, me), enter(other, them)])
  await Promise.all([complete(page), complete(other, { gender: 'man' })])
  await squish(page, them)
  await squish(other, me)
  return { me, them }
}

/** True once pictures really arrive, and not only a connection. */
const moving = (page: Page) => page.getByLabel('Momo', { exact: true }).evaluate((video: HTMLVideoElement) => video.videoWidth > 0 && video.currentTime > 0)

test('a video call, from ringing to hanging up', async ({ page, other }) => {
  const { them } = await match(page, other)
  await other.goto('/search')
  await expect(other.getByRole('heading', { name: 'Search' })).toBeVisible()
  await page.goto(`/chat/${them}`)
  await page.getByRole('button', { name: 'Call Momo' }).click()
  await expect(page.getByText('each of you can see the other’s internet address')).toBeVisible()
  await page.getByRole('button', { name: 'Video call' }).click()
  await expect(page.getByText('Ringing…')).toBeVisible()

  await expect(other.getByRole('heading', { name: 'Momo is calling' })).toBeVisible()
  await expect(other.getByText('each of you can see the other’s internet address')).toBeVisible()
  await other.getByRole('button', { name: 'Answer with video' }).click()
  for (const p of [page, other]) {
    await expect(p.getByText('You are talking')).toBeVisible({ timeout: 15_000 })
    await expect.poll(() => moving(p)).toBe(true)
  }
  // The call goes on while they look around.
  await other.getByRole('link', { name: 'Meet', exact: true }).click()
  await expect(other.getByText('You are talking')).toBeVisible()
  await expectFrame(other)
  await other.getByRole('button', { name: 'Turn microphone off' }).click()
  await expect(other.getByRole('button', { name: 'Turn microphone on' })).toBeVisible()

  await page.getByRole('button', { name: 'Hang up' }).click()
  for (const p of [page, other]) await expect(p.getByText('The call has ended.')).toBeVisible()
  await other.getByRole('button', { name: 'Close' }).click()
  await expect(other.getByRole('dialog')).toBeHidden()
})

test('declining, answering without a camera, and the end of the match', async ({ page, other }) => {
  const { me, them } = await match(page, other)
  await page.goto(`/chat/${them}`)
  const ring = async (kind: string) => {
    await page.getByRole('button', { name: 'Call Momo' }).click()
    await page.getByRole('button', { name: kind }).click()
  }
  await other.goto('/profile')
  await expect(other.getByRole('heading', { name: 'Your pictures' })).toBeVisible()
  await ring('Audio call')
  await other.getByRole('button', { name: 'Decline' }).click()
  await expect(page.getByText('Momo can’t talk right now.')).toBeVisible()
  await page.getByRole('button', { name: 'Close' }).click()

  await ring('Video call')
  await other.getByRole('button', { name: 'Answer without camera' }).click()
  await expect(other.getByText('You are talking')).toBeVisible({ timeout: 15_000 })
  await expect.poll(() => moving(other)).toBe(true)
  await expect(other.getByRole('button', { name: 'Turn camera off' })).toBeHidden()

  await squish(other, me, 'DELETE')
  for (const p of [page, other]) await expect(p.getByText('The call has ended.')).toBeVisible()
})

test('nobody answers when they are away', async ({ page, other }) => {
  const { them } = await match(page, other)
  await other.goto('about:blank')
  await page.goto(`/chat/${them}`)
  // They stay online for a moment, in case a page is only loading again.
  await expect.poll(async () => (await (await page.request.get('/api/chats')).json())[0].online, { timeout: 15_000 }).toBe(false)
  await page.getByRole('button', { name: 'Call Momo' }).click()
  await page.getByRole('button', { name: 'Audio call' }).click()
  await expect(page.getByText('Momo isn’t online right now.')).toBeVisible()
})
