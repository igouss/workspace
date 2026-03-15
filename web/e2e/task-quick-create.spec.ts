import { test, expect } from '@playwright/test';

const PROJECT = 'workspace';
const TITLE = `e2e-quick-create-${Date.now()}`;
let createdTaskId: number | null = null;

test.afterEach(async ({ request }) => {
  if (createdTaskId !== null) {
    await request.delete(`/workspace/api/projects/${PROJECT}/tasks/${createdTaskId}`);
    createdTaskId = null;
  }
});

test('quick-create form creates a task card in the planning column', async ({ page }) => {
  await page.goto(`/workspace?project=${PROJECT}`);

  // Wait for create form to be visible (switchProject sets display:flex)
  await expect(page.locator('#task-create-form')).toBeVisible();

  // Fill and submit the quick-create form
  await page.fill('#task-title-input', TITLE);
  await page.click('#task-create-form button[type="submit"]');

  // Card should appear in planning column
  const card = page.locator(`.kanban-col[data-status="planning"] .task-card`, { hasText: TITLE });
  await expect(card).toBeVisible();

  // Capture ID for afterEach cleanup
  const dataId = await card.getAttribute('data-id');
  if (dataId) createdTaskId = parseInt(dataId, 10);
});
