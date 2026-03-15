import { test, expect } from '@playwright/test';

const PROJECT = 'workspace';
const TITLE1 = `e2e-reorder-top-${Date.now()}`;
const TITLE2 = `e2e-reorder-bot-${Date.now()}`;
let task1Id: number | null = null;
let task2Id: number | null = null;

test.afterEach(async ({ request }) => {
  if (task2Id !== null) {
    await request.delete(`/workspace/api/projects/${PROJECT}/tasks/${task2Id}`);
    task2Id = null;
  }
  if (task1Id !== null) {
    await request.delete(`/workspace/api/projects/${PROJECT}/tasks/${task1Id}`);
    task1Id = null;
  }
});

test('drag card within column reorders it above the target card', async ({ page, request }) => {
  // Create two tasks — task1 gets lower position, task2 higher (appears below task1)
  const r1 = await request.post(`/workspace/api/projects/${PROJECT}/tasks`, {
    data: { title: TITLE1, status: 'planning' },
  });
  expect(r1.status()).toBe(201);
  task1Id = (await r1.json()).id;

  const r2 = await request.post(`/workspace/api/projects/${PROJECT}/tasks`, {
    data: { title: TITLE2, status: 'planning' },
  });
  expect(r2.status()).toBe(201);
  task2Id = (await r2.json()).id;

  await page.goto(`/workspace?project=${PROJECT}`);

  // Confirm both cards are in the planning column
  await expect(page.locator(`.task-card[data-id="${task1Id}"]`)).toBeVisible();
  await expect(page.locator(`.task-card[data-id="${task2Id}"]`)).toBeVisible();

  // task2 was created after task1, so it has a higher position and appears below task1
  // Drag task2 above task1: dispatch dragstart on task2, dragover+drop on task1
  // clientY defaults to 0 on dispatchEvent, which is above any rendered card's midY → dropHalf='above'
  await page.dispatchEvent(`.task-card[data-id="${task2Id}"]`, 'dragstart');

  const patchPromise = page.waitForResponse(
    res =>
      res.url().includes(`/tasks/${task2Id}/position`) &&
      res.request().method() === 'PATCH',
    { timeout: 8000 },
  );

  await page.dispatchEvent(`.task-card[data-id="${task1Id}"]`, 'dragover');
  await page.dispatchEvent(`.task-card[data-id="${task1Id}"]`, 'drop');

  const patchResp = await patchPromise;
  expect(patchResp.ok()).toBe(true);

  // After loadTasks() re-renders, task2 should appear before task1 in the planning column
  await page.waitForFunction(
    ([id1, id2]: [number, number]) => {
      const cards = Array.from(
        document.querySelectorAll(`.kanban-col[data-status="planning"] .task-card`),
      ) as HTMLElement[];
      const idx1 = cards.findIndex(c => c.dataset.id === String(id1));
      const idx2 = cards.findIndex(c => c.dataset.id === String(id2));
      return idx1 !== -1 && idx2 !== -1 && idx2 < idx1;
    },
    [task1Id, task2Id] as [number, number],
    { timeout: 8000 },
  );
});
