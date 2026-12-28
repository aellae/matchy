import { readFile } from 'node:fs/promises'
import type { Page } from '@playwright/test'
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

const sources = (page: Page) =>
  page.getByRole('img', { name: /^Your (profile )?picture/ }).evaluateAll((all) => all.map((image) => image.getAttribute('src')))

test('changing the order with buttons and by dragging', async ({ page }) => {
  await enter(page, newName())
  await page.goto('/profile')
  await page.getByLabel('Choose pictures').setInputFiles([picture('05'), picture('14'), picture('01')])
  await expect(page.getByRole('img', { name: 'Your picture 3' })).toBeVisible()
  const [a, b, c] = await sources(page)

  await page.getByRole('button', { name: 'Move picture 3 earlier' }).click()
  await expect.poll(() => sources(page)).toEqual([a, c, b])
  await expect(page.getByRole('button', { name: 'Move picture 3 later' })).toBeDisabled()

  // Not dragTo: it scrolls between pressing and moving, and then Chrome finds something else under the pointer.
  await page.getByRole('img', { name: 'Your picture 3' }).hover()
  const from = (await page.getByRole('img', { name: 'Your picture 3' }).boundingBox())!
  await page.mouse.down()
  await page.mouse.move(from.x + from.width / 2 + 10, from.y + from.height / 2 + 10, { steps: 3 })
  await page.getByRole('img', { name: 'Your profile picture' }).hover()
  await page.getByRole('img', { name: 'Your profile picture' }).hover()
  await page.mouse.up()
  await expect.poll(() => sources(page)).toEqual([b, a, c])
  await page.reload()
  await expect.poll(() => sources(page)).toEqual([b, a, c])
})

test('dropping files on the card adds them, and refuses other files', async ({ page }) => {
  await enter(page, newName())
  await page.goto('/profile')
  const drop = async (name: string, type: string, bytes: Buffer) => {
    const files = await page.evaluateHandle(
      ({ name, type, data }) => {
        const transfer = new DataTransfer()
        transfer.items.add(new File([Uint8Array.from(atob(data), (c) => c.charCodeAt(0))], name, { type }))
        return transfer
      },
      { name, type, data: bytes.toString('base64') },
    )
    await page.getByText('or drop them here').dispatchEvent('drop', { dataTransfer: files })
  }
  await drop('notes.txt', 'text/plain', Buffer.from('hello'))
  await expect(page.getByText('Use JPEG, PNG or WebP pictures.')).toBeVisible()
  await drop('heart.png', 'image/png', await readFile(picture('14')))
  await expect(page.getByRole('img', { name: 'Your profile picture' })).toBeVisible()
})

test('turning, cropping and filtering a picture', async ({ page }) => {
  await enter(page, newName())
  await page.goto('/profile')
  await page.getByLabel('Choose pictures').setInputFiles([picture('14')])
  const main = page.getByRole('img', { name: 'Your profile picture' })
  await expect(main).toBeVisible()
  const before = await main.getAttribute('src')

  await page.getByRole('button', { name: 'Edit picture 1' }).click()
  const dialog = page.getByRole('dialog', { name: 'Edit picture' })
  await dialog.getByRole('button', { name: 'Turn right' }).click()
  await dialog.getByRole('radio', { name: 'Square' }).check()
  await dialog.getByRole('radio', { name: 'Black and white' }).check()
  const slider = dialog.getByRole('slider', { name: 'Top to bottom' })
  await dialog.getByRole('slider', { name: 'Frame size' }).press('ArrowLeft')
  await expect(slider).toHaveValue('0.5')
  await slider.press('ArrowRight')
  await expect(slider).toHaveValue('0.55')

  const stage = dialog.getByTestId('stage')
  await stage.scrollIntoViewIfNeeded()
  const box = (await stage.boundingBox())!
  await page.mouse.move(box.x + box.width / 2, box.y + box.height / 2)
  await page.mouse.down()
  await page.mouse.move(box.x + box.width / 2, box.y + 2, { steps: 4 })
  await page.mouse.up()
  await expect(slider).toHaveValue('0')

  await dialog.getByRole('button', { name: 'Save picture' }).click()
  await expect(dialog).toBeHidden()
  await expect(main).not.toHaveAttribute('src', before!)
  await expect
    .poll(() => main.evaluate((image: HTMLImageElement) => image.naturalWidth > 0 && image.naturalWidth === image.naturalHeight))
    .toBe(true)
  await expectFrame(page)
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

test('unsaved changes are not lost without a question', async ({ page }) => {
  await enter(page, newName())
  await page.getByRole('link', { name: 'My profile' }).click()
  const about = page.getByLabel('About me')
  const question = page.getByRole('dialog', { name: 'Leave without saving?' })
  const meet = page.getByRole('link', { name: 'Meet', exact: true })
  await about.fill('I paint mochi.')
  await meet.click()
  await expect(question).toBeVisible()
  await question.getByRole('button', { name: 'Stay here' }).click()
  await expect(question).toBeHidden()
  await expect(page).toHaveURL('/profile')
  await expect(about).toHaveValue('I paint mochi.')

  await page.goBack()
  await expect(question).toBeVisible()
  await page.keyboard.press('Escape')
  await expect(about).toHaveValue('I paint mochi.')

  // Once saved, or never changed, there is nothing to ask.
  await page.getByRole('radio', { name: 'Woman', exact: true }).check()
  await page.getByLabel('Interests', { exact: true }).fill('painting')
  await page.getByRole('button', { name: 'Save', exact: true }).click()
  await expect(page.getByText('Saved.')).toBeVisible()
  await meet.click()
  await expect(page).toHaveURL('/browse')

  await page.goBack()
  await page.getByLabel('First name').fill('Yuki')
  await meet.click()
  await question.getByRole('button', { name: 'Leave without saving' }).click()
  await expect(page).toHaveURL('/browse')
})
