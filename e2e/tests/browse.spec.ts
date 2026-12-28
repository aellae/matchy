import { complete, enter, newName } from './people.ts'
import { expect, expectFrame, test } from './test.ts'

test('an unfinished profile comes first', async ({ page }) => {
  await enter(page, newName())
  await page.getByRole('link', { name: 'Meet people' }).click()
  await expect(page.getByRole('heading', { name: 'First, tell us about you' })).toBeVisible()
  await expectFrame(page)
})

test('suggestions can be sorted and filtered', async ({ page }) => {
  await enter(page, newName())
  await complete(page, { seeks: ['man'] })
  await page.getByRole('link', { name: 'Meet', exact: true }).click()
  const cards = page.getByRole('article')
  await expect(cards).toHaveCount(24)
  await expect(cards.first()).toContainText(/In your area|^.*\b\d km away/)
  await expectFrame(page)
  await page.getByRole('button', { name: 'Show more' }).click()
  // Other tests add people meanwhile, so one may show up on both pages and be left out.
  await expect.poll(() => cards.count()).toBeGreaterThan(40)

  await page.getByLabel('Sort by').selectOption('Age')
  const ages = async () => (await cards.getByRole('heading').allInnerTexts()).map((text) => Number(text.split(', ')[1]))
  await expect.poll(async () => (await ages())[0]).toBe(18)
  expect(await ages()).toEqual((await ages()).toSorted((a, b) => a - b))

  await page.getByRole('button', { name: 'Filters' }).click()
  await page.getByLabel('Youngest age').fill('30')
  await page.getByLabel('Oldest age').fill('35')
  await page.getByLabel('Distance, in km').fill('100')
  await page.getByRole('button', { name: 'Apply filters' }).click()
  await expect(page).toHaveURL(/maxAge=35/)
  await expect.poll(async () => (await ages()).every((age) => age >= 30 && age <= 35)).toBe(true)
  await expectFrame(page)

  // The address keeps everything.
  await page.reload()
  await expect(cards.first()).toBeVisible()
  await expect(page.getByLabel('Sort by')).toHaveValue('age')
})

test('searching near another city by interests', async ({ page }) => {
  await enter(page, newName())
  await complete(page)
  await page.getByRole('link', { name: 'Search', exact: true }).click()
  await page.getByLabel('Near a city or neighbourhood').fill('paris')
  await page.getByRole('button', { name: /^Paris, .*France/ }).click()
  await page.getByLabel('Distance, in km').fill('60')
  await page.getByLabel('They like all of these').fill('#tea')
  await page.getByRole('button', { name: 'Search', exact: true }).click()
  await expect(page).toHaveURL(/near=\d+/)
  const cards = page.getByRole('article')
  await expect(cards.first()).toContainText('France')
  await expect(cards.first()).toContainText('#tea')
  await expect(page.getByRole('main').getByText(/^Paris, .*France$/).first()).toBeVisible()
  await expectFrame(page)

  await page.getByRole('button', { name: 'Clear' }).click()
  await expect(page).toHaveURL('/search')
})

test('suggestions start from the saved preferences', async ({ page }) => {
  await enter(page, newName())
  await complete(page)
  await page.goto('/profile#preferences')
  await expect(page.getByRole('heading', { name: 'Your preferences' })).toBeFocused()
  await page.getByLabel('Youngest age').fill('30')
  await page.getByLabel('Oldest age').fill('35')
  await page.getByLabel('Distance, in km').fill('100')
  await page.getByRole('button', { name: 'Save preferences' }).click()
  await expect(page.getByText('Your preferences are saved.')).toBeVisible()
  await expectFrame(page)

  const cards = page.getByRole('article')
  const ages = async () => (await cards.getByRole('heading').allInnerTexts()).map((text) => Number(text.split(', ')[1]))
  await page.getByRole('link', { name: 'Meet', exact: true }).click()
  await expect(cards.first()).toBeVisible()
  expect((await ages()).every((age) => age >= 30 && age <= 35)).toBe(true)
  await expect(page).toHaveURL('/browse')
  await expectFrame(page)

  // The filters show them, and changing one counts only here.
  await page.getByRole('button', { name: 'Filters' }).click()
  await expect(page.getByLabel('Oldest age')).toHaveValue('35')
  await page.getByLabel('Youngest age').fill('')
  await page.getByLabel('Oldest age').fill('')
  await page.getByRole('button', { name: 'Apply filters' }).click()
  await expect.poll(async () => (await ages()).some((age) => age < 30 || age > 35)).toBe(true)
  await expect(page.getByLabel('Oldest age')).toHaveValue('')
  await expect(page.getByLabel('Distance, in km')).toHaveValue('100')
  await page.getByRole('button', { name: 'Back to my preferences' }).click()
  await expect(page).toHaveURL('/browse')
  await expect(page.getByLabel('Oldest age')).toHaveValue('35')

  // The search is a question of its own.
  await page.getByRole('link', { name: 'Search', exact: true }).click()
  await expect(page.getByRole('heading', { name: 'Search' })).toBeVisible()
  await expect(page.getByLabel('Oldest age')).toHaveValue('')
})

test('going back finds the list as it was left', async ({ page }) => {
  await enter(page, newName())
  await complete(page, { seeks: ['man'] })
  await page.getByRole('link', { name: 'Meet', exact: true }).click()
  const cards = page.getByRole('article')
  await expect(cards).toHaveCount(24)
  await page.getByRole('button', { name: 'Show more' }).click()
  await expect.poll(() => cards.count()).toBeGreaterThan(40)
  const chosen = cards.nth(36)
  const name = await chosen.getByRole('heading').innerText()
  await chosen.scrollIntoViewIfNeeded()
  await chosen.getByRole('link').click()
  await expect(page).toHaveURL(/\/people\//)
  await expect(page.getByRole('button', { name: 'Squish', exact: true })).toBeVisible()

  await page.goBack()
  await expect.poll(() => cards.count()).toBeGreaterThan(40)
  await expect(cards.filter({ hasText: name }).last()).toBeInViewport()

  // Opening the page anew starts from the top.
  await page.getByRole('link', { name: 'Search', exact: true }).click()
  await expect(page.getByRole('heading', { name: 'Search' })).toBeVisible()
  await page.getByRole('link', { name: 'Meet', exact: true }).click()
  await expect(cards).toHaveCount(24)
})

test('a list found again no longer shows who was squished', async ({ page }) => {
  await enter(page, newName())
  await complete(page, { seeks: ['man'] })
  await page.getByRole('link', { name: 'Meet', exact: true }).click()
  const link = page.getByRole('article').first().getByRole('link')
  const address = (await link.getAttribute('href'))!
  await link.click()
  await page.getByRole('button', { name: 'Squish', exact: true }).click()
  await expect(page.getByRole('button', { name: 'Take my squish back' })).toBeVisible()
  await page.goBack()
  await expect(page.getByRole('article').first()).toBeVisible()
  await expect(page.locator(`a[href="${address}"]`)).toHaveCount(0)
})
