import { expect, test as base } from '@playwright/test'

/** Every test fails if the page logs an error or a warning, as the subject demands. */
export const test = base.extend<{ cleanConsole: void }>({
  cleanConsole: [
    async ({ page }, use) => {
      const problems: string[] = []
      page.on('pageerror', (error) => problems.push(`uncaught: ${error.message}`))
      page.on('console', (message) => {
        if (['error', 'warning'].includes(message.type())) problems.push(`${message.type()}: ${message.text()}`)
      })
      await use()
      expect(problems, 'the console must stay clean').toEqual([])
    },
    { auto: true },
  ],
})

export { expect }
