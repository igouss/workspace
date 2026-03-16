import { defineConfig, devices } from '@playwright/test';

export default defineConfig({
  testDir: './e2e',
  outputDir: './test-results',
  reporter: [['list'], ['html', { open: 'never' }]],
  use: {
    baseURL: 'http://localhost:7691',
  },
  projects: [
    {
      name: 'chromium',
      use: { ...devices['Desktop Chrome'] },
    },
  ],
  webServer: {
    command: 'npm --prefix web run build && go run . -port 7691',
    url: 'http://localhost:7691/workspace/api/projects',
    reuseExistingServer: !process.env.CI,
    cwd: '../',
    timeout: 90000,
  },
});
