import { test, expect } from '@playwright/test';

const PROJECT = 'workspace';
const TITLE = `e2e-sse-${Date.now()}`;
let taskId: number | null = null;

test.afterEach(async ({ request }) => {
  if (taskId !== null) {
    await request.delete(`/workspace/api/projects/${PROJECT}/tasks/${taskId}`);
    taskId = null;
  }
});

test('task created via API appears in second browser context via SSE without reload', async ({
  browser,
  request,
  baseURL,
}) => {
  const serverURL = baseURL!;
  // Two independent browser contexts — each gets its own SSE connection
  const ctx1 = await browser.newContext({ baseURL: serverURL });
  const ctx2 = await browser.newContext({ baseURL: serverURL });

  try {
    const page1 = await ctx1.newPage();
    const page2 = await ctx2.newPage();

    // Load both pages (project must be active for SSE to connect)
    await page1.goto(`${serverURL}/workspace?project=${PROJECT}`);
    await page2.goto(`${serverURL}/workspace?project=${PROJECT}`);

    // Wait for both pages to have loaded the task board (SSE must be connected)
    await expect(page1.locator('.kanban-col[data-status="planning"]')).toBeVisible();
    await expect(page2.locator('.kanban-col[data-status="planning"]')).toBeVisible();

    // Create task via API — SSE event should trigger loadTasks() on both pages
    const resp = await request.post(`/workspace/api/projects/${PROJECT}/tasks`, {
      data: { title: TITLE, status: 'planning' },
    });
    expect(resp.status()).toBe(201);
    taskId = (await resp.json()).id;

    // page2 should receive the SSE event and show the card without any navigation
    // toBeVisible() auto-retries until the SSE event arrives and board re-renders
    await expect(
      page2.locator(`.task-card`, { hasText: TITLE }),
    ).toBeVisible({ timeout: 10000 });

    // page1 should also receive the event
    await expect(
      page1.locator(`.task-card`, { hasText: TITLE }),
    ).toBeVisible({ timeout: 5000 });
  } finally {
    await ctx1.close();
    await ctx2.close();
  }
});
