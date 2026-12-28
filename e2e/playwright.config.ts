import { defineConfig, devices } from '@playwright/test'

// Browsers bring a camera and a microphone for tests: moving colours and beeps.
const chrome = {
  ...devices['Desktop Chrome'],
  launchOptions: { args: ['--use-fake-device-for-media-stream', '--use-fake-ui-for-media-stream'] },
}
const firefox = {
  ...devices['Desktop Firefox'],
  launchOptions: { firefoxUserPrefs: { 'media.navigator.streams.fake': true, 'media.navigator.permission.disabled': true } },
}
const phone = { width: 375, height: 740 }

export default defineConfig({
  testDir: 'tests',
  forbidOnly: !!process.env.CI,
  // More browsers at once slow each other down until tests run out of time.
  workers: 2,
  reporter: 'list',
  use: { baseURL: 'http://localhost:3142', trace: 'retain-on-failure' },
  projects: [
    { name: 'chrome', use: chrome },
    { name: 'chrome-phone', use: { ...chrome, viewport: phone } },
    { name: 'firefox', use: firefox },
    { name: 'firefox-phone', use: { ...firefox, viewport: phone } },
  ],
  webServer: [{
    command: './tmp/api-e2e serve',
    cwd: '..',
    url: 'http://localhost:3142/api/health',
    reuseExistingServer: false,
    gracefulShutdown: { signal: 'SIGTERM', timeout: 5000 },
  }, {
    command: 'node forty-two.ts',
    url: 'http://localhost:3143/health',
    reuseExistingServer: false,
  }],
})
