import { enter, fillRegistration, join, linkFromMail, newName, password, signIn } from './people.ts'
import { expect, expectFrame, test } from './test.ts'

test('from joining to signing out', async ({ page, context }) => {
  const name = newName()
  await page.goto('/')
  await page.getByRole('link', { name: 'Join Matchy' }).click()
  await expectFrame(page)
  await join(page, name)

  await page.goto(await linkFromMail(page, `${name}@example.com`, 'Confirm your email address'))
  await page.getByRole('button', { name: 'Confirm my address' }).click()
  await expect(page.getByRole('heading', { name: 'You’re in!' })).toBeVisible()

  await signIn(page, name)
  await expect(page.getByRole('heading', { name: 'Hi, Momo!' })).toBeVisible()
  await page.reload()
  await expect(page.getByRole('banner')).toContainText(name)
  expect(await page.evaluate(() => document.cookie), 'scripts must not see the session').toBe('')

  // One click from any page, even one that doesn't exist.
  await page.goto('/no/such/page')
  await page.getByRole('button', { name: 'Sign out' }).click()
  await expect(page.getByRole('banner').getByRole('link', { name: 'Sign in' })).toBeVisible()
  expect(await context.cookies()).toEqual([])
})

test('a forgotten password can be replaced', async ({ page }) => {
  const name = newName()
  const changed = 'seven quiet lanterns'
  await join(page, name)
  await page.goto('/forgotten')
  await page.getByLabel('Email').fill(`${name}@example.com`)
  await page.getByRole('button', { name: 'Send the link' }).click()
  await expect(page.getByRole('status')).toContainText('a link is on its way')

  await page.goto(await linkFromMail(page, `${name}@example.com`, 'Choose a new password'))
  await page.getByLabel('New password').fill(changed)
  await page.getByRole('button', { name: 'Change password' }).click()
  await expect(page.getByRole('heading', { name: 'All set' })).toBeVisible()
  await signIn(page, name, changed)
  await expect(page.getByRole('heading', { name: 'Hi, Momo!' })).toBeVisible()
})

test('a link without its token says so', async ({ page }) => {
  for (const path of ['/confirm', '/reset']) {
    await page.goto(path)
    await expect(page.getByRole('heading', { name: 'This link is incomplete' })).toBeVisible()
  }
})

test('the browser catches simple mistakes without asking the server', async ({ page }) => {
  await page.goto('/join')
  await fillRegistration(page, 'x')
  await page.getByRole('button', { name: 'Join' }).click()
  await expect(page.getByLabel('Username')).toBeFocused()
  await expect(page.getByRole('heading', { name: 'Join Matchy' })).toBeVisible()
})

test.describe('refusals', () => {
  test.use({ refusalsExpected: true })

  test('explains problems next to their field', async ({ page }) => {
    await page.goto('/join')
    await fillRegistration(page, newName())
    await page.getByLabel('Password', { exact: true }).fill('Farfalla99')
    await page.getByRole('button', { name: 'Join' }).click()
    const field = page.getByLabel('Password', { exact: true })
    await expect(field).toHaveAccessibleDescription(/common word/)
    await expect(field).toBeFocused()
    await expectFrame(page)
  })

  test('an unconfirmed account can ask for a new link', async ({ page }) => {
    const name = newName()
    await join(page, name)
    const first = await linkFromMail(page, `${name}@example.com`, 'Confirm your email address')
    await signIn(page, name)
    await expect(page.getByRole('alert')).toContainText('Confirm your email address first')
    await page.getByRole('link', { name: 'Send a new link' }).click()
    await page.getByLabel('Email').fill(`${name}@example.com`)
    await page.getByRole('button', { name: 'Send the link' }).click()
    await linkFromMail(page, `${name}@example.com`, 'Confirm your email address', [first])

    await page.goto(first)
    await page.getByRole('button', { name: 'Confirm my address' }).click()
    await expect(page.getByRole('alert')).toContainText('expired or was already used')
  })

  test('a wrong password reveals nothing', async ({ page }) => {
    await signIn(page, newName(), password)
    await expect(page.getByRole('alert')).toHaveText(/The username or the password is not right/)
  })
})

test('signing in leads to the page that asked for it', async ({ page }) => {
  const name = newName()
  await enter(page, name)
  const signOut = page.getByRole('button', { name: 'Sign out' })
  const fill = async () => {
    await page.getByLabel('Username').fill(name)
    await page.getByLabel('Password', { exact: true }).fill(password)
    await page.getByRole('main').getByRole('button', { name: 'Sign in' }).click()
  }
  await signOut.click()
  await expect(signOut).toBeHidden()
  await page.goto('/activity?list=you-viewed')
  await expect(page).toHaveURL('/sign-in')
  await fill()
  await expect(page).toHaveURL('/activity?list=you-viewed')

  // Signing out is the end of a visit: the next person starts at home.
  await signOut.click()
  await expect(page).toHaveURL('/sign-in')
  await fill()
  await expect(page).toHaveURL('/')
})

test('a page notices that its session ended elsewhere, with a clean console', async ({ page }) => {
  await enter(page, newName())
  // Outside the page, like another tab that shares the cookie.
  const { csrfToken } = await (await page.request.get('/api/session')).json()
  const headers = { 'X-CSRF-Token': csrfToken as string, Origin: 'http://localhost:3142' }
  expect((await page.request.delete('/api/session', { headers })).ok()).toBe(true)
  await expect(page.getByRole('button', { name: 'Sign out' })).toBeHidden()
})
