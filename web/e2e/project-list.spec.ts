import { test, expect } from '@playwright/test';

test('project list renders with at least one project including "workspace"', async ({ page }) => {
  await page.goto('/workspace');
  await expect(page.locator('.project-item').first()).toBeVisible();
  const count = await page.locator('.project-item').count();
  expect(count).toBeGreaterThan(0);
  await expect(page.locator('.project-item', { hasText: 'workspace' })).toBeVisible();
});
