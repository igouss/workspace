import { test, expect } from '@playwright/test';

test('project switch activates board with 4 columns', async ({ page }) => {
  await page.goto('/workspace?project=workspace');

  // URL should reflect the project param
  await expect(page).toHaveURL(/\?project=workspace/);

  // Board title should be visible
  await expect(page.locator('#board-project-title')).toBeVisible();

  // Wait for columns to become visible (switchProject shows them)
  await expect(page.locator('.kanban-col[data-status="planning"]')).toBeVisible();

  // All 4 columns must be present
  await expect(page.locator('.kanban-col[data-status]')).toHaveCount(4);
});
