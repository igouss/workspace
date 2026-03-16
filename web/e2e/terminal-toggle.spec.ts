import { test, expect } from '@playwright/test';

test('terminal pane is visible when Terminal tab is active', async ({ page }) => {
  await page.goto('/workspace?project=workspace');

  // Terminal tab should be active by default
  const termTab = page.locator('.panel-tab', { hasText: 'Terminal' });
  await expect(termTab).toHaveClass(/panel-tab--active/);

  // Terminal area should be in the DOM
  const termArea = page.locator('#terminal-area');
  await expect(termArea).toBeVisible();

  // Switch to Chat tab — terminal pane becomes hidden
  await page.click('.panel-tab:has-text("Chat")');
  const chatTab = page.locator('.panel-tab', { hasText: 'Chat' });
  await expect(chatTab).toHaveClass(/panel-tab--active/);

  // Switch back to Terminal
  await page.click('.panel-tab:has-text("Terminal")');
  await expect(termTab).toHaveClass(/panel-tab--active/);
  await expect(termArea).toBeVisible();
});
