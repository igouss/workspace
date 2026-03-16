import type { Project, Session, Task, TaskStatus, Label, User, GSDStructure, TreeNode, Comment } from './types';

const BASE = '/workspace/api';

export class ApiError extends Error {
  constructor(public readonly status: number, message: string) {
    super(message);
    this.name = 'ApiError';
  }
}

async function req<T>(url: string, options?: RequestInit): Promise<T> {
  const res = await fetch(url, options);
  if (!res.ok) {
    const text = await res.text();
    throw new ApiError(res.status, `${res.status} ${res.statusText}: ${text}`);
  }
  return res.json() as Promise<T>;
}

export function getProjects(): Promise<Project[]> {
  return req<Project[]>(`${BASE}/projects`);
}

export function getSessions(project: string): Promise<Session[]> {
  return req<Session[]>(`${BASE}/projects/${encodeURIComponent(project)}/sessions`);
}

export function createSession(project: string, name: string): Promise<Session> {
  return req<Session>(`${BASE}/projects/${encodeURIComponent(project)}/sessions`, {
    method: 'POST',
    headers: { 'Content-Type': 'application/json' },
    body: JSON.stringify({ name }),
  });
}

export function deleteSession(project: string, name: string): Promise<void> {
  return fetch(
    `${BASE}/projects/${encodeURIComponent(project)}/sessions/${encodeURIComponent(name)}`,
    { method: 'DELETE' }
  ).then(r => {
    if (!r.ok) throw new Error(`${r.status} ${r.statusText}`);
  });
}

export function getTasks(project: string, includeArchived = false): Promise<Task[]> {
  const qs = includeArchived ? '?include_archived=true' : '';
  return req<Task[]>(`${BASE}/projects/${encodeURIComponent(project)}/tasks${qs}`);
}

export function createTask(project: string, title: string, status?: TaskStatus): Promise<Task> {
  return req<Task>(`${BASE}/projects/${encodeURIComponent(project)}/tasks`, {
    method: 'POST',
    headers: { 'Content-Type': 'application/json' },
    body: JSON.stringify({ title, status: status ?? 'planning' }),
  });
}

export function updateTask(
  project: string,
  id: number,
  body: Partial<{
    title: string;
    description: string;
    status: TaskStatus;
    assignee_id: number | null;
    due_date: string | null;
    label_ids: number[];
    archived: boolean;
    parent_id: number | null;
  }>
): Promise<Task> {
  return req<Task>(
    `${BASE}/projects/${encodeURIComponent(project)}/tasks/${id}`,
    {
      method: 'PUT',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify(body),
    }
  );
}

export function deleteTask(project: string, id: number, cascade = false): Promise<void> {
  const qs = cascade ? '?cascade=true' : '';
  return fetch(
    `${BASE}/projects/${encodeURIComponent(project)}/tasks/${id}${qs}`,
    { method: 'DELETE' }
  ).then(r => {
    if (!r.ok) throw new Error(`${r.status} ${r.statusText}`);
  });
}

export function repositionTask(
  project: string,
  id: number,
  beforeId: number | null,
  afterId: number | null
): Promise<void> {
  return fetch(
    `${BASE}/projects/${encodeURIComponent(project)}/tasks/${id}/position`,
    {
      method: 'PATCH',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify({ before_id: beforeId, after_id: afterId }),
    }
  ).then(r => {
    if (!r.ok) throw new Error(`${r.status} ${r.statusText}`);
  });
}

export function getLabels(project: string): Promise<Label[]> {
  return req<Label[]>(`${BASE}/projects/${encodeURIComponent(project)}/labels`);
}

export function createLabel(project: string, name: string, color: string): Promise<Label> {
  return req<Label>(`${BASE}/projects/${encodeURIComponent(project)}/labels`, {
    method: 'POST',
    headers: { 'Content-Type': 'application/json' },
    body: JSON.stringify({ name, color }),
  });
}

export function getUsers(): Promise<User[]> {
  return req<User[]>(`${BASE}/users`);
}

export function getGSDStructure(project: string): Promise<GSDStructure> {
  return req<GSDStructure>(`${BASE}/projects/${encodeURIComponent(project)}/gsd/structure`);
}

export function getGSDFiles(project: string): Promise<{ tree: TreeNode[] }> {
  return req<{ tree: TreeNode[] }>(`${BASE}/projects/${encodeURIComponent(project)}/gsd/files`);
}

export function getGSDFile(project: string, path: string): Promise<string> {
  return fetch(`${BASE}/projects/${encodeURIComponent(project)}/gsd/file?path=${encodeURIComponent(path)}`)
    .then(r => {
      if (!r.ok) throw new Error(`${r.status}`);
      return r.json().then((d: { path: string; content: string }) => d.content);
    });
}

export function getComments(project: string, taskId: number): Promise<Comment[]> {
  return req<Comment[]>(`${BASE}/projects/${encodeURIComponent(project)}/tasks/${taskId}/comments`);
}

export function postComment(
  project: string,
  taskId: number,
  body: string,
  commentType: 'user' | 'agent' | 'tool'
): Promise<Comment> {
  return req<Comment>(
    `${BASE}/projects/${encodeURIComponent(project)}/tasks/${taskId}/comments`,
    {
      method: 'POST',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify({ body, comment_type: commentType }),
    }
  );
}

export function startAgent(project: string, taskId: number): Promise<void> {
  return fetch(
    `${BASE}/projects/${encodeURIComponent(project)}/tasks/${taskId}/agent`,
    { method: 'POST' }
  ).then(r => {
    if (!r.ok && r.status !== 202) throw new Error(`${r.status}`);
  });
}

export function abortAgent(project: string, taskId: number): Promise<void> {
  return fetch(
    `${BASE}/projects/${encodeURIComponent(project)}/tasks/${taskId}/agent`,
    { method: 'DELETE' }
  ).then(r => {
    if (!r.ok) throw new Error(`${r.status}`);
  });
}

/**
 * Returns '#000' or '#fff' for readable text on a given hex background.
 * Ports the monolith formula exactly: 0.299R + 0.587G + 0.114B, threshold 140.
 */
export function labelTextColor(hexColor: string): string {
  const c = hexColor.replace('#', '');
  if (c.length < 6) return '#fff';
  const r = parseInt(c.slice(0, 2), 16);
  const g = parseInt(c.slice(2, 4), 16);
  const b = parseInt(c.slice(4, 6), 16);
  const lum = 0.299 * r + 0.587 * g + 0.114 * b;
  return lum > 140 ? '#111' : '#fff';
}
