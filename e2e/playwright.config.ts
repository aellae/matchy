import { defineConfig, devices } from '@playwright/test'

const phone = { width: 375, height: 740 }

export default defineConfig({
  testDir: 'tests',
  forbidOnly: !!process.env.CI,
  reporter: 'list',
  use: { baseURL: 'http://localhost:3142', trace: 'retain-on-failure' },
  projects: [
    { name: 'chrome', use: devices['Desktop Chrome'] },
    { name: 'chrome-phone', use: { ...devices['Desktop Chrome'], viewport: phone } },
    { name: 'firefox', use: devices['Desktop Firefox'] },
    { name: 'firefox-phone', use: { ...devices['Desktop Firefox'], viewport: phone } },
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
