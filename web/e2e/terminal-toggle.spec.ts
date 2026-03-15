import { test, expect } from '@playwright/test';

test('terminal toggle button collapses and expands the terminal area', async ({ page }) => {
  await page.goto('/workspace?project=workspace');

  const termArea = page.locator('#terminal-area');

  // Initial state: terminal is expanded (HTML sets class="expanded")
  await expect(termArea).toHaveClass(/expanded/);
  await expect(termArea).not.toHaveClass(/collapsed/);

  // Click toggle → collapses
  await page.click('#terminal-toggle');
  await expect(termArea).toHaveClass(/collapsed/);
  await expect(termArea).not.toHaveClass(/expanded/);

  // Click toggle again → expands
  await page.click('#terminal-toggle');
  await expect(termArea).toHaveClass(/expanded/);
  await expect(termArea).not.toHaveClass(/collapsed/);
});
