import { expect, test as base, type Page } from '@playwright/test'

type Fixtures = {
  /** Set to true in tests that provoke a refusal: Chrome prints every 4xx answer. */
  refusalsExpected: boolean
  cleanConsole: void
}

/** Every test fails if the page logs an error or a warning, as the subject demands. */
export const test = base.extend<Fixtures>({
  refusalsExpected: [false, { option: true }],
  cleanConsole: [
    async ({ page, refusalsExpected }, use) => {
      const problems: string[] = []
      page.on('pageerror', (error) => problems.push(`uncaught: ${error.message}`))
      page.on('console', (message) => {
        if (!['error', 'warning'].includes(message.type())) return
        if (refusalsExpected && /^Failed to load resource: .* status of 4\d\d/.test(message.text())) return
        problems.push(`${message.type()}: ${message.text()}`)
      })
      await use()
      expect(problems, 'the console must stay clean').toEqual([])
    },
    { auto: true },
  ],
})

export { expect }

export async function expectFrame(page: Page) {
  for (const role of ['banner', 'main', 'contentinfo'] as const) await expect(page.getByRole(role)).toBeVisible()
  const overflow = await page.evaluate(() => document.documentElement.scrollWidth - window.innerWidth)
  expect(overflow, 'nothing may stick out sideways').toBeLessThanOrEqual(0)
}
