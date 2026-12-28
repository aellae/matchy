import { complete, linkFromMail, newName, password } from './people.ts'
import { expect, expectFrame, test } from './test.ts'

test('the choice is remembered and wins over the browser', async ({ page }) => {
  await page.goto('/')
  await expect(page.locator('html')).toHaveAttribute('lang', 'en')
  await page.getByRole('button', { name: 'Italiano' }).click()
  await expect(page.getByRole('heading', { name: 'Due mochi, un cuore' })).toBeVisible()
  await expect(page.locator('html')).toHaveAttribute('lang', 'it')
  await page.goto('/join')
  await expect(page.getByRole('heading', { name: 'Iscriviti a Matchy' })).toBeVisible()
  await page.getByRole('button', { name: 'English' }).click()
  await expect(page.getByRole('heading', { name: 'Join Matchy' })).toBeVisible()
})

test.describe('with an Italian browser', () => {
  test.use({ locale: 'it-IT', refusalsExpected: true })

  test('pages, refusals and emails are in Italian', async ({ page }) => {
    const name = newName()
    await page.goto('/join')
    for (const [label, value] of [['Nome utente', name], ['Email', `${name}@example.com`], ['Nome', 'Momo'], ['Cognome', 'Mochi'],
      ['Data di nascita', '2000-01-31'], ['Password', 'Farfalla99']] as const) {
      await page.getByLabel(label, { exact: true }).fill(value)
    }
    await page.getByRole('button', { name: 'Iscriviti' }).click()
    await expect(page.getByLabel('Password', { exact: true })).toHaveAccessibleDescription(/parola o una password comune/)
    await page.getByLabel('Password', { exact: true }).fill(password)
    await page.getByRole('button', { name: 'Iscriviti' }).click()
    await expect(page.getByRole('heading', { name: 'Controlla la posta' })).toBeVisible()
    await page.goto(await linkFromMail(page, `${name}@example.com`, 'Conferma il tuo indirizzo email'))
    await page.getByRole('button', { name: 'Conferma il mio indirizzo' }).click()
    await page.getByRole('main').getByRole('link', { name: 'Accedi' }).click()
    await page.getByLabel('Nome utente').fill(name)
    await page.getByLabel('Password', { exact: true }).fill(password)
    await page.getByRole('main').getByRole('button', { name: 'Accedi' }).click()
    await expect(page.getByRole('heading', { name: 'Ciao, Momo!' })).toBeVisible()
    await complete(page)

    // Longer words must fit too, on a phone as well.
    for (const [path, title] of [['/profile', 'Il tuo profilo'], ['/browse', 'Qualcuno per te'], ['/search', 'Cerca'],
      ['/activity', 'Attività'], ['/news', 'Novità'], ['/chat', 'Chat'], ['/dates', 'Appuntamenti']] as const) {
      await page.goto(path)
      await expect(page.getByRole('heading', { level: 1, name: title })).toBeVisible()
      await expectFrame(page)
    }
  })
})
