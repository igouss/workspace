import { signal } from '@preact/signals';
import type { Project, Task, Session, Label, User } from './types';
import { getProjects, getTasks, getSessions, getLabels, getUsers } from './api';

export const modalTask = signal<Task | null>(null);

// ── Module-level signals ──────────────────────────────────────────────────────

export const activeProject = signal<string | null>(
  new URLSearchParams(window.location.search).get('project')
);

export const projects = signal<Project[]>([]);
export const tasks = signal<Task[]>([]);
export const sessions = signal<Session[]>([]);
export const labels = signal<Label[]>([]);
export const users = signal<User[]>([]);
export const showArchived = signal<boolean>(false);
export const showGSD = signal<boolean>(false);

// ── Load helpers ──────────────────────────────────────────────────────────────

export async function loadTasks(): Promise<void> {
  if (activeProject.value === null) return;
  tasks.value = await getTasks(activeProject.value, showArchived.value);
}

export async function loadSessions(): Promise<void> {
  if (activeProject.value === null) return;
  sessions.value = await getSessions(activeProject.value);
}

export async function loadLabels(): Promise<void> {
  if (activeProject.value === null) return;
  labels.value = await getLabels(activeProject.value);
}

export async function loadUsers(): Promise<void> {
  users.value = await getUsers();
}

// ── Project switching ─────────────────────────────────────────────────────────

export function switchProject(name: string): void {
  activeProject.value = name;
  history.pushState(null, '', `?project=${encodeURIComponent(name)}`);
  loadTasks();
  loadSessions();
  loadLabels();
}

// ── Bootstrap ─────────────────────────────────────────────────────────────────

export async function loadProjects(): Promise<void> {
  const list = await getProjects();
  projects.value = list;
  if (activeProject.value !== null) {
    const found = list.some(p => p.name === activeProject.value);
    if (found) {
      switchProject(activeProject.value);
    }
  }
}
