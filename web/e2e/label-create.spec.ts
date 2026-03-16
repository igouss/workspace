import { test, expect } from '@playwright/test';

const PROJECT = 'workspace';
const TASK_TITLE = `e2e-label-task-${Date.now()}`;
const LABEL_NAME = `e2e-lbl-${Date.now()}`;
let taskId: number | null = null;
let labelId: number | null = null;

test.afterEach(async ({ request }) => {
  if (labelId !== null) {
    await request.delete(`/workspace/api/projects/${PROJECT}/labels/${labelId}`);
    labelId = null;
  }
  if (taskId !== null) {
    await request.delete(`/workspace/api/projects/${PROJECT}/tasks/${taskId}`);
    taskId = null;
  }
});

test('create label in modal, assign it, save — chip renders on card', async ({
  page,
  request,
}) => {
  // Create task via API
  const resp = await request.post(`/workspace/api/projects/${PROJECT}/tasks`, {
    data: { title: TASK_TITLE, status: 'planning' },
  });
  expect(resp.status()).toBe(201);
  taskId = (await resp.json()).id;

  await page.goto(`/workspace?project=${PROJECT}`);

  // Open the modal by clicking the card body (not a button inside it)
  await page.click(`.task-card[data-id="${taskId}"]`);
  await expect(page.locator('#modal-overlay')).toBeVisible();

  // Fill new label name and click "Add Label"
  await page.fill('#new-label-name', LABEL_NAME);

  const labelPostPromise = page.waitForResponse(
    res =>
      res.url().includes('/labels') &&
      res.request().method() === 'POST',
    { timeout: 8000 },
  );
  await page.click('#new-label-form button');
  const labelResp = await labelPostPromise;
  expect(labelResp.status()).toBe(201);
  const labelBody = await labelResp.json();
  labelId = labelBody.id;

  // Label chip button appears in the modal — click it to select the label
  // (The button wraps a visually-hidden checkbox; click the visible button directly)
  const labelBtn = page.locator(`#label-chips button`).filter({ has: page.locator(`input[value="${labelId}"]`) });
  await expect(labelBtn).toBeVisible();
  await labelBtn.click();

  // Save the modal
  const putPromise = page.waitForResponse(
    res =>
      res.url().includes(`/tasks/${taskId}`) &&
      res.request().method() === 'PUT',
    { timeout: 8000 },
  );
  await page.click('#modal-save');
  const putResp = await putPromise;
  expect(putResp.ok()).toBe(true);

  // Modal closes; card on board should now show a .label-chip with the label name
  await expect(page.locator('#modal-overlay')).toBeHidden();
  const card = page.locator(`.task-card[data-id="${taskId}"]`);
  await expect(card.locator('.label-chip', { hasText: LABEL_NAME })).toBeVisible();
});
