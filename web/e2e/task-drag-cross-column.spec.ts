import { test, expect } from '@playwright/test';

const PROJECT = 'workspace';
const TITLE = `e2e-drag-cross-${Date.now()}`;
let taskId: number | null = null;

test.afterEach(async ({ request }) => {
  if (taskId !== null) {
    await request.delete(`/workspace/api/projects/${PROJECT}/tasks/${taskId}`);
    taskId = null;
  }
});

test('drag card from planning to in_progress column changes its status', async ({ page, request }) => {
  // Create task in planning via API
  const resp = await request.post(`/workspace/api/projects/${PROJECT}/tasks`, {
    data: { title: TITLE, status: 'planning' },
  });
  expect(resp.status()).toBe(201);
  const task = await resp.json();
  taskId = task.id;

  await page.goto(`/workspace?project=${PROJECT}`);

  // Wait for card to appear in planning column
  const sourceCard = page.locator(`.task-card[data-id="${taskId}"]`);
  await expect(sourceCard).toBeVisible();

  // dragId is a let-scoped variable inside the app script — cannot be set via window.dragId.
  // Dispatch dragstart on the source card: this triggers the addEventListener('dragstart') handler
  // which sets the script-scope dragId and dragSourceStatus.
  await page.dispatchEvent(`.task-card[data-id="${taskId}"]`, 'dragstart');

  // Register the PATCH response listener before triggering drop
  const patchPromise = page.waitForResponse(
    res => res.url().includes(`/tasks/${taskId}/status`) && res.request().method() === 'PATCH',
    { timeout: 8000 },
  );

  // Dispatch dragover then drop on the target column (bubbles to onColDrop handler)
  await page.dispatchEvent('.kanban-col[data-status="in_progress"]', 'dragover');
  await page.dispatchEvent('.kanban-col[data-status="in_progress"]', 'drop');

  const patchResp = await patchPromise;
  // Server returns 204 No Content for successful status PATCH
  expect(patchResp.ok()).toBe(true);

  // After PATCH succeeds, loadTasks() re-renders — card should now be in in_progress
  await expect(
    page.locator(`.kanban-col[data-status="in_progress"] .task-card[data-id="${taskId}"]`)
  ).toBeVisible();

  // And should no longer be in planning
  await expect(
    page.locator(`.kanban-col[data-status="planning"] .task-card[data-id="${taskId}"]`)
  ).toHaveCount(0);
});
