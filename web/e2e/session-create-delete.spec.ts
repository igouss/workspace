import { test, expect } from '@playwright/test';

const PROJECT = 'workspace';
const SESSION_NAME = `e2e-sess-${Date.now()}`;

test.afterEach(async ({ request }) => {
  // Best-effort cleanup in case UI delete didn't fire
  await request
    .delete(`/workspace/api/projects/${PROJECT}/sessions/${encodeURIComponent(SESSION_NAME)}`)
    .catch(() => {/* ignore 404 — session already gone */});
});

test('create session via form — appears in list; delete button removes it', async ({ page }) => {
  await page.goto(`/workspace?project=${PROJECT}`);

  // Session panel is visible after project loads
  await expect(page.locator('#session-name-input')).toBeVisible();

  // Fill and submit the create form
  await page.fill('#session-name-input', SESSION_NAME);
  await page.keyboard.press('Enter');

  // Session card should appear in #session-list
  const sessionList = page.locator('#session-list');
  await expect(sessionList.locator('.session-name-label', { hasText: SESSION_NAME })).toBeVisible();

  // Find the delete button on our session card and click it
  const sessionCard = sessionList.locator('.session-card', { hasText: SESSION_NAME });
  const delBtn = sessionCard.locator('.session-del-btn');
  await expect(delBtn).toBeVisible();

  const deletePromise = page.waitForResponse(
    res =>
      res.url().includes(`/sessions/${encodeURIComponent(SESSION_NAME)}`) &&
      res.request().method() === 'DELETE',
    { timeout: 8000 },
  );
  await delBtn.click();
  const deleteResp = await deletePromise;
  expect(deleteResp.status()).toBe(204);

  // Session should be gone from the list
  await expect(sessionList.locator('.session-name-label', { hasText: SESSION_NAME })).toHaveCount(0);
});
