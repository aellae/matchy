import { enter, linkFromMail, newName, password } from './people.ts'
import { expect, expectFrame, test } from './test.ts'

const picture = (frame: string) => `../art/frames/frame-${frame}.png`

test('filling in a profile', async ({ page }) => {
  await enter(page, newName())
  await page.getByRole('link', { name: 'My profile' }).click()
  await expectFrame(page)
  await expect(page.getByText('Still missing: your gender, a few words about you, your interests, and where you are.')).toBeVisible()

  await page.getByRole('radio', { name: 'Woman', exact: true }).check()
  await page.getByRole('checkbox', { name: 'Men', exact: true }).check()
  await page.getByLabel('About me').fill('I <b>paint</b> mochi.')
  await page.getByLabel('Interests', { exact: true }).fill('#Vegan')
  await page.keyboard.press('Enter')
  await expect(page.getByRole('button', { name: 'Remove vegan' })).toBeVisible()
  // The last one is never confirmed with Enter, and still counts.
  await page.getByLabel('Interests', { exact: true }).fill('painting')
  await page.getByRole('button', { name: 'Save', exact: true }).click()
  await expect(page.getByText('Saved.')).toBeVisible()

  await page.getByLabel('City or neighbourhood').fill('firenze')
  await page.getByRole('button', { name: /^Florence, .*Italy/ }).click()
  await expect(page.getByText('Chosen by you.')).toBeVisible()
  await expect(page.getByText('Your profile is complete.')).toBeVisible()

  await page.reload()
  await expect(page.getByRole('radio', { name: 'Woman', exact: true })).toBeChecked()
  await expect(page.getByRole('checkbox', { name: 'Men', exact: true })).toBeChecked()
  await expect(page.getByLabel('About me')).toHaveValue('I <b>paint</b> mochi.')
  await expect(page.getByRole('list', { name: 'Your interests' }).getByRole('listitem')).toHaveCount(2)
  await expect(page.getByText('Your profile is complete.')).toBeVisible()
  await expectFrame(page)
})

test('adding, ordering and removing pictures', async ({ page }) => {
  await enter(page, newName())
  await page.goto('/profile')
  await page.getByLabel('Choose pictures').setInputFiles([picture('05'), picture('14')])
  const main = page.getByRole('img', { name: 'Your profile picture' })
  const second = page.getByRole('img', { name: 'Your picture 2' })
  await expect(second).toBeVisible()
  await expect.poll(() => second.evaluate((image: HTMLImageElement) => image.naturalWidth)).toBeGreaterThan(0)

  const chosen = await second.getAttribute('src')
  await page.getByRole('button', { name: 'Make picture 2 your profile picture' }).click()
  await expect(main).toHaveAttribute('src', chosen!)
  await expectFrame(page)

  await page.getByRole('button', { name: 'Remove picture 1' }).click()
  await expect(second).toBeHidden()
  expect((await page.request.get(chosen!)).status(), 'a removed picture is gone').toBe(404)
  await page.getByRole('button', { name: 'Remove picture 1' }).click()
  await expect(main).toBeHidden()
})

test('the position is asked for only after pressing the button', async ({ page, context }) => {
  await context.grantPermissions(['geolocation'])
  await context.setGeolocation({ latitude: 43.7731234, longitude: 11.2559876 })
  await page.addInitScript(() => {
    const ask = navigator.geolocation.getCurrentPosition.bind(navigator.geolocation)
    navigator.geolocation.getCurrentPosition = (...args) => {
      document.documentElement.dataset.asked = 'yes'
      ask(...args)
    }
  })
  await enter(page, newName())
  await page.goto('/profile')
  await expect(page.getByRole('heading', { name: 'Where you are' })).toBeVisible()
  expect(await page.evaluate(() => document.documentElement.dataset.asked)).toBeUndefined()

  await page.getByRole('button', { name: 'Use my position' }).click()
  await expect(page.getByText('From your device, rounded to about 100 metres.')).toBeVisible()
  await page.getByRole('button', { name: 'Remove my location' }).click()
  await expect(page.getByText('From your device')).toBeHidden()
  await expect(page.getByText(/Still missing: .*where you are/)).toBeVisible()
})

test('a refused position leads to the search by hand', async ({ page }) => {
  await page.addInitScript(() => {
    navigator.geolocation.getCurrentPosition = (_, refuse) => refuse?.({ code: 1 } as GeolocationPositionError)
  })
  await enter(page, newName())
  await page.goto('/profile')
  await page.getByRole('button', { name: 'Use my position' }).click()
  await expect(page.getByText('search for your city or neighbourhood instead')).toBeVisible()
  await expect(page.getByLabel('City or neighbourhood')).toBeVisible()
})

test('changing the name and the email address', async ({ page }) => {
  const name = newName()
  await enter(page, name)
  await page.goto('/profile')
  await page.getByLabel('First name').fill('Yuki')
  await page.getByRole('button', { name: 'Save name' }).click()
  await expect(page.getByText('Your name is saved.')).toBeVisible()

  const address = `${name}.new@example.com`
  await page.getByLabel('New email').fill(address)
  await page.getByLabel('Your password').fill(password)
  await page.getByRole('button', { name: 'Change email' }).click()
  await expect(page.getByText('Your address changes once you open it.')).toBeVisible()
  await page.reload()
  await expect(page.getByText(`${name}@example.com`)).toBeVisible()

  await page.goto(await linkFromMail(page, address, 'Confirm your new email address'))
  await page.getByRole('button', { name: 'Use this address' }).click()
  await page.getByRole('link', { name: 'Go to my profile' }).click()
  await expect(page.getByText(address)).toBeVisible()
  await page.goto('/')
  await expect(page.getByRole('heading', { name: 'Hi, Yuki!' })).toBeVisible()
})

test('visitors are sent to sign in', async ({ page }) => {
  await page.goto('/profile')
  await expect(page).toHaveURL('/sign-in')
})

test.describe('refusals', () => {
  test.use({ refusalsExpected: true })

  test('a disguised file is refused with words', async ({ page }) => {
    await enter(page, newName())
    await page.goto('/profile')
    await page.getByLabel('Choose pictures').setInputFiles({
      name: 'cat.png',
      mimeType: 'image/png',
      buffer: Buffer.from('<svg xmlns="http://www.w3.org/2000/svg" onload="alert(1)"/>'),
    })
    await expect(page.getByText('We can’t read this file').or(page.getByText("We can't read this file"))).toBeVisible()
    await expect(page.getByRole('img', { name: 'Your profile picture' })).toBeHidden()
  })

  test('a wrong password does not change the address', async ({ page }) => {
    await enter(page, newName())
    await page.goto('/profile')
    await page.getByLabel('New email').fill(`${newName()}@example.com`)
    await page.getByLabel('Your password').fill('not my password')
    await page.getByRole('button', { name: 'Change email' }).click()
    await expect(page.getByLabel('Your password')).toBeFocused()
    await expect(page.getByLabel('Your password')).toHaveAttribute('aria-invalid', 'true')
  })
})
