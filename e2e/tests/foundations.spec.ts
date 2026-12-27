import type { Page } from '@playwright/test'
import { expect, test } from './test.ts'

async function expectFrame(page: Page) {
  for (const role of ['banner', 'main', 'contentinfo'] as const) await expect(page.getByRole(role)).toBeVisible()
  const overflow = await page.evaluate(() => document.documentElement.scrollWidth - window.innerWidth)
  expect(overflow, 'nothing may stick out sideways').toBeLessThanOrEqual(0)
}

test('the home page reaches the server and the database', async ({ page }) => {
  await page.goto('/')
  await expect(page.getByText('Everything is connected.')).toBeVisible()
  await expectFrame(page)
})

test('an unknown page explains itself and leads back', async ({ page }) => {
  await page.goto('/no/such/page')
  await expect(page.getByRole('heading', { name: 'There is nothing here' })).toBeVisible()
  await expectFrame(page)
  await page.getByRole('link', { name: 'Back to the start' }).click()
  await expect(page.getByText('Everything is connected.')).toBeVisible()
})

test('the painted palette is applied', async ({ page }) => {
  await page.goto('/')
  await expect(page.locator('body')).toHaveCSS('background-color', 'rgb(8, 6, 7)')
})
