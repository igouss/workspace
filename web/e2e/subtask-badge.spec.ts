import { test, expect } from '@playwright/test';

const PROJECT = 'workspace';
const PARENT_TITLE = `e2e-parent-${Date.now()}`;
const CHILD_TITLE = `e2e-child-${Date.now()}`;
let parentId: number | null = null;
let childId: number | null = null;

test.afterEach(async ({ request }) => {
  // Delete child first (foreign-key order)
  if (childId !== null) {
    await request.delete(`/workspace/api/projects/${PROJECT}/tasks/${childId}`);
    childId = null;
  }
  if (parentId !== null) {
    await request.delete(`/workspace/api/projects/${PROJECT}/tasks/${parentId}`);
    parentId = null;
  }
});

test('child-count badge shows ▸ 1 when a subtask is linked via parent_id', async ({
  page,
  request,
}) => {
  // Create parent task
  const pr = await request.post(`/workspace/api/projects/${PROJECT}/tasks`, {
    data: { title: PARENT_TITLE, status: 'planning' },
  });
  expect(pr.status()).toBe(201);
  parentId = (await pr.json()).id;

  // Create child task
  const cr = await request.post(`/workspace/api/projects/${PROJECT}/tasks`, {
    data: { title: CHILD_TITLE, status: 'planning' },
  });
  expect(cr.status()).toBe(201);
  childId = (await cr.json()).id;

  // Link child to parent via PUT with parent_id sentinel
  const linkResp = await request.put(`/workspace/api/projects/${PROJECT}/tasks/${childId}`, {
    data: {
      title: CHILD_TITLE,
      status: 'planning',
      parent_id: parentId,
    },
  });
  expect(linkResp.ok()).toBe(true);

  await page.goto(`/workspace?project=${PROJECT}`);

  // Parent card should show the child-count badge with "▸ 1"
  const parentCard = page.locator(`.task-card[data-id="${parentId}"]`);
  await expect(parentCard).toBeVisible();
  const badge = parentCard.locator('.child-count-badge');
  await expect(badge).toBeVisible();
  await expect(badge).toContainText('▸ 1');
});
