import { test, expect } from '@playwright/test';

const PROJECT = 'workspace';
const TITLE = `e2e-delete-${Date.now()}`;

test('deleting a task from the modal removes the card', async ({ page, request }) => {
  // Create task via API
  const resp = await request.post(`/workspace/api/projects/${PROJECT}/tasks`, {
    data: { title: TITLE, status: 'planning' },
  });
  expect(resp.status()).toBe(201);
  const task = await resp.json();
  const taskId: number = task.id;

  await page.goto(`/workspace?project=${PROJECT}`);

  // Wait for card and open modal
  const card = page.locator(`.task-card[data-id="${taskId}"]`);
  await expect(card).toBeVisible();
  await card.click();

  // Modal should open
  await expect(page.locator('#modal-overlay')).toBeVisible();

  // Delete via modal button
  await page.click('#modal-delete');

  // Modal should close
  await expect(page.locator('#modal-overlay')).toBeHidden();

  // Card should be gone
  await expect(page.locator(`.task-card[data-id="${taskId}"]`)).toHaveCount(0);
  // No afterEach DELETE needed — modal-delete removes the task via API
});
