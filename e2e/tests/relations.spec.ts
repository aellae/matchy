import type { Page } from '@playwright/test'
import { complete, enter, newName } from './people.ts'
import { expect, expectFrame, test } from './test.ts'

async function pair(page: Page, other: Page) {
  const [me, them] = [newName(), newName()]
  await Promise.all([enter(page, me), enter(other, them)])
  await Promise.all([complete(page, { gender: 'woman' }), complete(other, { gender: 'man', place: 'prato' })])
  return { me, them }
}

const news = (page: Page) => page.getByRole('link', { name: /^News/ })

test('from a visit to a match and its end', async ({ page, other }) => {
  const { me, them } = await pair(page, other)
  await other.goto('/browse')
  await expect(other.getByRole('article').first()).toBeVisible()

  await page.goto(`/people/${them}`)
  await expect(page.getByRole('heading', { level: 1 })).toHaveText(/^Momo Mochi, \d+$/)
  await expect(page.getByText('Online now')).toBeVisible()
  await expect(page.getByText('I paint mochi.')).toBeVisible()
  await expectFrame(page)
  await expect(other.getByRole('status').getByText('Momo looked at your profile')).toBeVisible()
  await expect(news(other)).toHaveText(/1 unread/)

  await page.getByRole('button', { name: 'Squish', exact: true }).click()
  await expect(page.getByText('You squished Momo.')).toBeVisible()
  const toast = other.getByRole('link', { name: 'Momo squished you' })
  await toast.click()
  await expect(other).toHaveURL(`/people/${me}`)
  await expect(other.getByText('Squish back, and it’s a match.')).toBeVisible()

  // Both see the match, whoever completed it.
  await other.getByRole('button', { name: 'Squish back' }).click()
  for (const one of [page, other]) {
    await expect(one.getByRole('heading', { name: 'It’s a match!' })).toBeVisible()
    await one.getByRole('button', { name: 'Continue' }).click()
    await expect(one.getByText('You are a match.')).toBeVisible()
  }

  await page.getByRole('button', { name: 'End the match' }).click()
  await page.getByRole('dialog').getByRole('button', { name: 'End the match' }).click()
  await expect(other.getByRole('heading', { name: 'The match ended' })).toBeVisible()
  for (const one of [page, other]) await one.getByRole('button', { name: 'Continue' }).click()

  await news(other).click()
  await expect(other.getByText('Momo ended your match')).toBeVisible()
  await expect(news(other)).toHaveText('News')
  await expectFrame(other)

  await page.getByRole('link', { name: 'Activity' }).click()
  await expect(page.getByRole('article')).toHaveCount(1)
  await page.getByRole('button', { name: 'You viewed' }).click()
  await expect(page.getByRole('article')).toHaveCount(1)
  await expectFrame(page)
})

test('without a picture nobody can be squished', async ({ page }) => {
  await enter(page, newName())
  await complete(page, { picture: false })
  await page.goto('/people/arjun_tea26')
  await expect(page.getByRole('button', { name: 'Squish', exact: true })).toBeDisabled()
  await page.getByRole('link', { name: 'add a profile picture' }).click()
  await expect(page).toHaveURL('/profile')
})

test('reporting is confirmed first and happens once', async ({ page }) => {
  await enter(page, newName())
  await complete(page)
  await page.goto('/people/giulia_snow48')
  await page.getByRole('button', { name: 'Report as fake' }).click()
  await page.getByRole('button', { name: 'Cancel' }).click()
  await page.getByRole('button', { name: 'Report as fake' }).click()
  await page.getByRole('dialog').getByRole('button', { name: 'Report' }).click()
  await expect(page.getByText('You reported this account as fake.')).toBeVisible()
})

test.describe('blocking', () => {
  test.use({ refusalsExpected: true })

  test('hides both and can be undone', async ({ page, other }) => {
    const { me, them } = await pair(page, other)
    await other.goto(`/people/${me}`)
    await expect(other.getByRole('button', { name: 'Squish', exact: true })).toBeVisible()
    await page.goto(`/people/${them}`)
    await page.getByRole('button', { name: 'Block' }).click()
    await page.getByRole('dialog').getByRole('button', { name: 'Block' }).click()
    await expect(page).toHaveURL('/browse')
    await expect(other.getByRole('heading', { name: 'We can’t find this person' })).toBeVisible()
    await page.goto(`/people/${them}`)
    await expect(page.getByRole('heading', { name: 'We can’t find this person' })).toBeVisible()

    await page.goto('/profile')
    await page.getByRole('button', { name: `Unblock ${them}` }).click()
    await expect(page.getByRole('heading', { name: 'People you blocked' })).toBeHidden()
    await page.goto(`/people/${them}`)
    await expect(page.getByRole('button', { name: 'Squish', exact: true })).toBeVisible()
  })
})
