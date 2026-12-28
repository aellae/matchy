import { complete, enter, newName, squish } from './people.ts'
import { expect, expectFrame, test } from './test.ts'

test.use({ timezoneId: 'Europe/Rome' })

test('asking out, changing the time, and the end of the match', async ({ page, other }) => {
  const [me, them] = [newName(), newName()]
  await Promise.all([enter(page, me), enter(other, them)])
  await Promise.all([complete(page), complete(other, { gender: 'man' })])
  await squish(page, them)
  await squish(other, me)
  await other.goto('/dates')
  await expect(other.getByText('Nothing planned yet.')).toBeVisible()

  const day = new Date(Date.now() + 7 * 86_400_000).toISOString().slice(0, 10)
  await page.goto(`/chat/${them}`)
  await page.getByRole('link', { name: 'Plan a date' }).click()
  const form = page.getByRole('dialog', { name: 'Plan a date' })
  await expect(form.getByLabel('With')).toHaveValue(them)
  await form.getByLabel('Place', { exact: true }).fill('Caffè <i>Rivoire</i>')
  await form.getByLabel('Day and time').fill(`${day}T19:30`)
  await expect(form.getByLabel('Time zone of the place')).toHaveValue('Europe/Rome')
  await form.getByRole('button', { name: 'Ask them out' }).click()
  const mine = page.getByRole('article', { name: 'Date with Momo' })
  const theirs = other.getByRole('article', { name: 'Date with Momo' })
  await expect(mine).toContainText('Waiting for Momo to answer.')
  await expect(mine).toContainText('Caffè <i>Rivoire</i>')
  await expectFrame(page)

  // The open page of the other hears about it.
  await expect(theirs).toContainText('Momo is asking you out.')
  await expect(other.getByRole('status').getByRole('link', { name: 'Momo asked you out' })).toBeVisible()
  await expectFrame(other)
  await theirs.getByRole('button', { name: 'Yes, let’s go' }).click()
  await expect(theirs).toContainText('It’s a date!')
  await expect(mine).toContainText('It’s a date!')

  await mine.getByRole('button', { name: 'Change' }).click()
  const change = page.getByRole('dialog', { name: 'Change the date with Momo' })
  await expect(change.getByLabel('Day and time')).toHaveValue(`${day}T19:30`)
  await expect(change.getByText('Momo will have to say yes again.')).toBeVisible()
  await change.getByLabel('Time zone of the place').selectOption('Asia/Tokyo')
  await change.getByRole('button', { name: 'Propose the change' }).click()
  await expect(mine).toContainText('Waiting for Momo to answer.')
  await expect(theirs).toContainText('Asia/Tokyo time. For you:')
  await theirs.getByRole('button', { name: 'Yes, let’s go' }).click()
  await expect(mine).toContainText('It’s a date!')

  await squish(other, me, 'DELETE')
  for (const date of [mine, theirs]) {
    await expect(date).toContainText('Cancelled.')
    await expect(date.getByRole('button')).toHaveCount(0)
  }
})
