import { enter, newName } from './people.ts'
import { expect, expectFrame, test } from './test.ts'

test('joining and coming back with 42', async ({ page }) => {
  await page.goto('/sign-in')
  await page.getByRole('link', { name: 'Continue with 42' }).click()
  await expect(page.getByRole('heading', { name: 'Almost there' })).toBeVisible()
  await expectFrame(page)
  await expect(page.getByLabel('First name')).toHaveValue('Zoé')
  await page.getByLabel('Username').fill(newName())
  await page.getByLabel('Date of birth').fill('1999-05-05')
  await page.getByRole('button', { name: 'Join' }).click()
  await expect(page.getByRole('heading', { name: 'Hi, Zoé!' })).toBeVisible()

  await page.getByRole('button', { name: 'Sign out' }).click()
  await page.getByRole('link', { name: 'Sign in' }).click()
  await page.getByRole('link', { name: 'Continue with 42' }).click()
  await expect(page.getByRole('heading', { name: 'Hi, Zoé!' })).toBeVisible()
})

test('connecting 42 to an account', async ({ page }) => {
  await enter(page, newName())
  await page.goto('/profile')
  await page.getByRole('link', { name: 'Connect 42' }).click()
  await page.getByRole('button', { name: 'Disconnect 42' }).click()
  await expect(page.getByRole('link', { name: 'Connect 42' })).toBeVisible()
  await expectFrame(page)
})

test('a refusal is explained', async ({ page }) => {
  await page.goto('/sign-in?problem=refused')
  await expect(page.getByRole('alert')).toContainText('nothing happened')
})
