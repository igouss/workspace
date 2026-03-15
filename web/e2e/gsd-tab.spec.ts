import { test, expect } from '@playwright/test';

test('GSD tab shows gsd-panel and hides project list; board tab restores board', async ({
  page,
}) => {
  await page.goto('/workspace?project=workspace');

  // Initial state: board tab is active, project list is visible, gsd-panel hidden
  await expect(page.locator('#project-list')).toBeVisible();
  await expect(page.locator('#gsd-panel')).toBeHidden();

  // Click the GSD tab
  await page.click('#tab-gsd');

  // GSD panel should now be visible; project list hidden
  await expect(page.locator('#gsd-panel')).toBeVisible();
  await expect(page.locator('#project-list')).toBeHidden();

  // Click the Board tab to restore
  await page.click('#tab-board');

  // Board view restored: project list visible, gsd-panel hidden
  await expect(page.locator('#project-list')).toBeVisible();
  await expect(page.locator('#gsd-panel')).toBeHidden();
});
