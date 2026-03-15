import { defineConfig, devices } from '@playwright/test';

export default defineConfig({
  testDir: './e2e',
  outputDir: './test-results',
  reporter: [['list'], ['html', { open: 'never' }]],
  use: {
    baseURL: 'http://localhost:7690',
  },
  projects: [
    {
      name: 'chromium',
      use: { ...devices['Desktop Chrome'] },
    },
  ],
  webServer: {
    command: 'go run . -port 7690',
    url: 'http://localhost:7690/workspace',
    reuseExistingServer: !process.env.CI,
    cwd: '../',
    timeout: 60000,
  },
});
