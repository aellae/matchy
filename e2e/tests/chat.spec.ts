import { complete, enter, newName, squish } from './people.ts'
import { expect, expectFrame, test } from './test.ts'

test('breaking the ice and seeing the other type', async ({ page, other }) => {
  const [me, them] = [newName(), newName()]
  await Promise.all([enter(page, me), enter(other, them)])
  await Promise.all([complete(page), complete(other, { gender: 'man' })])
  await squish(page, them)
  await squish(other, me)
  await Promise.all([page.goto(`/chat/${them}`), other.goto(`/chat/${me}`)])
  const ideas = page.getByRole('region', { name: 'Ideas to break the ice' })
  await expect(ideas.getByRole('listitem')).toHaveCount(3)
  await expectFrame(page)

  // An idea is only written down. It stays ours to change and to send.
  const first = ideas.getByRole('listitem').first().getByRole('button')
  await expect(first).toHaveText(/#(tea|painting|cats)/)
  const idea = await first.innerText()
  await ideas.getByRole('button', { name: 'Other ideas' }).click()
  await expect(first).not.toHaveText(idea)
  const chosen = await first.innerText()
  await first.click()
  const input = page.getByLabel('Message', { exact: true })
  await expect(input).toBeFocused()
  await expect(input).toHaveValue(chosen)
  await expect(other.getByRole('log')).not.toContainText(chosen)

  await expect(other.getByText('Momo is typing…')).toBeHidden()
  await input.press('End')
  await input.pressSequentially(' :)')
  await expect(other.getByText('Momo is typing…')).toBeVisible()
  await expect(page.getByText('Momo is typing…')).toBeHidden()
  await expectFrame(other)
  await page.getByRole('button', { name: 'Send' }).click()
  await expect(other.getByRole('log')).toContainText(`Momo: ${chosen} :)`)
  await expect(other.getByText('Momo is typing…')).toBeHidden()
  await expect(ideas).toBeHidden()

  // Without a message it passes by itself.
  await input.pressSequentially('hm')
  await expect(other.getByText('Momo is typing…')).toBeVisible()
  await expect(other.getByText('Momo is typing…')).toBeHidden({ timeout: 10_000 })
})

test('chatting live, from any page, until the match ends', async ({ page, other }) => {
  const [me, them] = [newName(), newName()]
  await Promise.all([enter(page, me), enter(other, them)])
  await Promise.all([complete(page), complete(other, { gender: 'man' })])
  await squish(page, them)
  await squish(other, me)
  await page.goto('/chat')
  await expect(page.getByText('It’s a match. Say hello!')).toBeVisible()
  await expectFrame(page)
  await page.getByRole('link', { name: /It’s a match/ }).click()

  // The other is somewhere else and sees it arrive.
  await other.goto('/search')
  await expect(other.getByRole('heading', { name: 'Search' })).toBeVisible()
  await page.getByLabel('Message', { exact: true }).fill('Hello <img src=x onerror=alert(1)> 🍡')
  await page.keyboard.press('Enter')
  await expect(page.getByRole('log')).toContainText('You: Hello <img src=x onerror=alert(1)> 🍡')
  await expect(page.getByLabel('Message', { exact: true })).toHaveValue('')
  await expect(other.getByRole('link', { name: /^Chat 1 unread/ })).toBeVisible()
  await other.getByRole('status').getByRole('link', { name: 'Momo wrote to you' }).click()
  await expect(other.getByRole('log')).toContainText('Momo: Hello <img')
  await expect(other.getByRole('link', { name: 'Chat', exact: true })).toBeVisible()
  await expectFrame(other)

  await other.getByLabel('Message', { exact: true }).fill('Hi back')
  await other.getByRole('button', { name: 'Send' }).click()
  await expect(page.getByRole('log')).toContainText('Momo: Hi back')

  // What is said during a lost connection arrives afterwards.
  await page.evaluate(() => window.dispatchEvent(new Event('pagehide')))
  await other.getByLabel('Message', { exact: true }).fill('Are you there?')
  await other.getByRole('button', { name: 'Send' }).click()
  await expect(other.getByRole('log')).toContainText('You: Are you there?')
  await expect(page.getByRole('log')).not.toContainText('Are you there?')
  await page.evaluate(() => window.dispatchEvent(new Event('online')))
  await expect(page.getByRole('log')).toContainText('Momo: Are you there?', { timeout: 10_000 })

  await squish(other, me, 'DELETE')
  await expect(page.getByRole('heading', { name: 'This chat is closed' })).toBeVisible()
  await expectFrame(page)
})
