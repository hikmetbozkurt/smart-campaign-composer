import { defineConfig } from '@playwright/test'

import { readSetting } from './e2e/settings'

export default defineConfig({
  testDir: 'e2e',
  outputDir: 'test-results',
  reporter: 'list',
  // One at a time: the tests share the send rate and the faults of the mock provider.
  workers: 1,
  forbidOnly: true,
  // Longer than the sending of the largest campaign here.
  timeout: 90_000,
  expect: { timeout: 10_000 },
  use: {
    baseURL: readSetting('WEB_URL'),
    locale: 'tr-TR',
    screenshot: 'only-on-failure',
    trace: 'retain-on-failure',
  },
})
