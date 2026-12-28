import { readFile } from 'node:fs/promises'
import type { Page } from '@playwright/test'
import { complete, enter, newName } from './people.ts'
import { expect, expectFrame, test } from './test.ts'

/** Answers for OpenStreetMap, so that tests neither need nor bother it. */
async function fakeTiles(page: Page) {
  const asked: { url: string; referer?: string }[] = []
  const body = await readFile('../art/frames/frame-14.png')
  await page.route('https://tile.openstreetmap.org/**', async (route) => {
    asked.push({ url: route.request().url(), referer: (await route.request().allHeaders()).referer })
    await route.fulfill({ contentType: 'image/png', body })
  })
  return asked
}

test('only people who chose the map are on it', async ({ page, other }) => {
  const [anna, bob] = [newName(), newName()]
  await enter(page, anna)
  await complete(page, { place: 'reykjavik', seeks: ['man'] })
  await enter(other, bob)
  await complete(other, { place: 'reykjavik', gender: 'man', seeks: ['woman'] })
  const asked = await fakeTiles(page)
  await page.goto('/map')
  await expect(page.getByText('You are not on the map.')).toBeVisible()
  await expect(page.getByRole('link', { name: 'OpenStreetMap contributors' })).toBeVisible()
  await expectFrame(page)
  await expect.poll(() => asked.length).toBeGreaterThan(3)
  expect(asked[0]!.url).toMatch(/^https:\/\/tile\.openstreetmap\.org\/6\/\d+\/\d+\.png$/)
  expect(asked[0]!.referer, 'the address of the page stays here').toBe('http://localhost:3142/')

  const onMap = async () => {
    const { people } = await (await page.request.get('/api/map')).json()
    return (people as { username: string }[]).some(({ username }) => username === bob)
  }
  expect(await onMap()).toBe(false)
  await other.goto('/profile')
  await other.getByRole('button', { name: 'Show me on the map' }).click()
  await expect(other.getByText('You are on the map.')).toBeVisible()
  expect(await onMap()).toBe(true)
  await other.getByRole('button', { name: 'Leave the map' }).click()
  await expect(other.getByText('You are not on the map.')).toBeVisible()
  expect(await onMap()).toBe(false)
})

test('moving the map and opening a person', async ({ page }) => {
  await enter(page, newName())
  await complete(page)
  await fakeTiles(page)
  // One person, whatever the demo data holds.
  await page.route('**/api/map', async (route) => {
    const answer = await (await route.fetch()).json()
    const person = { ...answer.people[0], ...answer.home }
    await route.fulfill({ json: { ...answer, people: [person] } })
  })
  await page.goto('/map')
  const map = page.getByRole('application')
  const person = map.getByRole('button')
  await expect(person).toHaveCount(1)
  const left = async () => (await person.boundingBox())!.x
  const before = await left()

  await map.press('ArrowLeft')
  await expect.poll(left).toBeCloseTo(before + 80, 0)
  await person.hover()
  await page.mouse.down()
  const { x, y } = (await person.boundingBox())!
  await page.mouse.move(x - 56, y + 24, { steps: 5 })
  await page.mouse.up()
  await expect.poll(left).toBeLessThan(before + 30)
  await expect(page, 'dragging a person does not open them').toHaveURL('/map')

  await page.getByRole('button', { name: 'Back to my area' }).click()
  await expect.poll(left).toBeCloseTo(before, 0)
  await page.getByRole('button', { name: 'Zoom in' }).click()
  await expect.poll(left).toBeCloseTo(before, 0)
  await person.click()
  await expect(page).toHaveURL(/\/people\//)
})
