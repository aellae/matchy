import { expect, expectFrame, test } from './test.ts'

test('the server reaches the database', async ({ request }) => {
  expect((await request.get('/api/health')).status()).toBe(200)
})

test('the home page shows both mochi and the logo', async ({ page }) => {
  await page.goto('/')
  await expect(page.getByRole('heading', { name: 'Two mochi, one heart' })).toBeVisible()
  // Every picture must really load: a wrong path would show as a broken image.
  await expect
    .poll(() => page.locator('img').evaluateAll((all) => all.map((img) => (img as HTMLImageElement).naturalWidth > 0)))
    .toEqual([true, true, true])
  await expectFrame(page)
})

test('an unknown page explains itself and leads back', async ({ page }) => {
  await page.goto('/no/such/page')
  await expect(page.getByRole('heading', { name: 'There is nothing here' })).toBeVisible()
  await expectFrame(page)
  await page.getByRole('link', { name: 'Back to the start' }).click()
  await expect(page.getByRole('heading', { name: 'Two mochi, one heart' })).toBeVisible()
})

test('our colours and our own fonts are used', async ({ page }) => {
  const hosts = new Set<string>()
  page.on('request', (request) => hosts.add(new URL(request.url()).host))
  await page.goto('/')
  await expect(page.locator('body')).toHaveCSS('background-color', 'rgb(251, 243, 228)')
  const loaded = await page.evaluate(async () => {
    await document.fonts.ready
    return [...document.fonts].filter((font) => font.status === 'loaded').map((font) => font.family.replaceAll('"', ''))
  })
  expect(loaded).toEqual(expect.arrayContaining(['Mali', 'Nunito Variable']))
  expect([...hosts]).toEqual(['localhost:3142'])
})

test('nothing moves for people who ask for less motion', async ({ page }) => {
  await page.emulateMedia({ reducedMotion: 'reduce' })
  await page.goto('/')
  expect(await page.evaluate(() => document.getAnimations().length)).toBe(0)
})

test('the design page stays out of the finished site', async ({ page }) => {
  await page.goto('/design')
  await expect(page.getByRole('heading', { name: 'There is nothing here' })).toBeVisible()
})
