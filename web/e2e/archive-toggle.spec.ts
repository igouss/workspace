import { test, expect } from '@playwright/test';

const PROJECT = 'workspace';
const TITLE = `e2e-archive-${Date.now()}`;
let taskId: number | null = null;

test.afterEach(async ({ request }) => {
  if (taskId !== null) {
    await request.delete(`/workspace/api/projects/${PROJECT}/tasks/${taskId}`);
    taskId = null;
  }
});

test('archive button hides done card; archive toggle reveals archived card', async ({
  page,
  request,
}) => {
  // Create a done task — archive button only appears on done+non-archived cards
  const resp = await request.post(`/workspace/api/projects/${PROJECT}/tasks`, {
    data: { title: TITLE, status: 'done' },
  });
  expect(resp.status()).toBe(201);
  taskId = (await resp.json()).id;

  await page.goto(`/workspace?project=${PROJECT}`);

  // Card is in the done column with an archive button
  const card = page.locator(`.task-card[data-id="${taskId}"]`);
  await expect(card).toBeVisible();
  const archiveBtn = card.locator('.task-archive-btn');
  await expect(archiveBtn).toBeVisible();

  // Click archive — PATCH fires to set archived:true, then loadTasks re-renders
  const putPromise = page.waitForResponse(
    res =>
      res.url().includes(`/tasks/${taskId}`) &&
      res.request().method() === 'PUT',
    { timeout: 8000 },
  );
  await archiveBtn.click();
  const putResp = await putPromise;
  expect(putResp.ok()).toBe(true);

  // Card should disappear from the non-archived view
  await expect(card).toHaveCount(0);

  // Click the archive toggle to show archived tasks
  await page.click('#archive-toggle');

  // Archived card should reappear with the archived-card style
  const archivedCard = page.locator(`.task-card[data-id="${taskId}"].archived-card`);
  await expect(archivedCard).toBeVisible();
});
