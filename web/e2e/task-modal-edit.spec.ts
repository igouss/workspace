import { test, expect } from '@playwright/test';

const PROJECT = 'workspace';
const ORIG_TITLE = `e2e-modal-edit-orig-${Date.now()}`;
const NEW_TITLE = `e2e-modal-edit-new-${Date.now()}`;
let taskId: number | null = null;

test.afterEach(async ({ request }) => {
  if (taskId !== null) {
    await request.delete(`/workspace/api/projects/${PROJECT}/tasks/${taskId}`);
    taskId = null;
  }
});

test('editing title in modal and saving updates the card', async ({ page, request }) => {
  // Create task via API
  const resp = await request.post(`/workspace/api/projects/${PROJECT}/tasks`, {
    data: { title: ORIG_TITLE, status: 'planning' },
  });
  expect(resp.status()).toBe(201);
  const task = await resp.json();
  taskId = task.id;

  await page.goto(`/workspace?project=${PROJECT}`);

  // Wait for card and click to open modal
  const card = page.locator(`.task-card[data-id="${taskId}"]`);
  await expect(card).toBeVisible();
  await card.click();

  // Modal opens with original title
  await expect(page.locator('#modal-overlay')).toBeVisible();
  await expect(page.locator('#modal-title')).toHaveValue(ORIG_TITLE);

  // Clear and type new title
  await page.fill('#modal-title', NEW_TITLE);

  // Save the modal
  await page.click('#modal-save');

  // Modal should close
  await expect(page.locator('#modal-overlay')).toBeHidden();

  // Card title should reflect the new name
  const updatedCard = page.locator(`.task-card[data-id="${taskId}"]`);
  await expect(updatedCard.locator('.task-card-title')).toHaveText(NEW_TITLE);
});
