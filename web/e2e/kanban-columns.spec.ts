import { test, expect } from '@playwright/test';

test('4 kanban columns render with correct status labels', async ({ page }) => {
  await page.goto('/workspace?project=workspace');

  // Wait for columns to be visible
  await expect(page.locator('.kanban-col[data-status="planning"]')).toBeVisible();

  // Exactly 4 columns
  await expect(page.locator('.kanban-col[data-status]')).toHaveCount(4);

  // Column headers match expected labels
  const headers = page.locator('.kanban-col-header');
  await expect(headers.filter({ hasText: 'Planning' })).toHaveCount(1);
  await expect(headers.filter({ hasText: 'In Progress' })).toHaveCount(1);
  await expect(headers.filter({ hasText: 'Testing' })).toHaveCount(1);
  await expect(headers.filter({ hasText: 'Done' })).toHaveCount(1);
});
