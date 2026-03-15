import { test, expect } from '@playwright/test';

const PROJECT = 'workspace';
const TITLE = `e2e-modal-open-${Date.now()}`;
let taskId: number | null = null;

test.afterEach(async ({ request }) => {
  if (taskId !== null) {
    await request.delete(`/workspace/api/projects/${PROJECT}/tasks/${taskId}`);
    taskId = null;
  }
});

test('clicking a task card opens the modal with matching title', async ({ page, request }) => {
  // Create task via API
  const resp = await request.post(`/workspace/api/projects/${PROJECT}/tasks`, {
    data: { title: TITLE, status: 'planning' },
  });
  expect(resp.status()).toBe(201);
  const task = await resp.json();
  taskId = task.id;

  await page.goto(`/workspace?project=${PROJECT}`);

  // Wait for the card to appear
  const card = page.locator(`.task-card[data-id="${taskId}"]`);
  await expect(card).toBeVisible();

  // Click the card to open modal
  await card.click();

  // Modal overlay should be visible
  await expect(page.locator('#modal-overlay')).toBeVisible();

  // Modal title input should contain the task title
  await expect(page.locator('#modal-title')).toHaveValue(TITLE);
});
