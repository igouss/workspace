import { signal } from '@preact/signals';
import type { Project, Task, Session, Label, User } from './types';
import { getProjects, getTasks, getSessions, getLabels, getUsers } from './api';

export const modalTask = signal<Task | null>(null);

// GSD viewer state — selectedFile drives both the sidebar highlight and the main pane.
export const gsdSelectedFile = signal<string | null>(null);

// Agent runtime state — IMPORTANT: always replace (not mutate) to trigger signal re-render.
// Wrong:  agentRunning.value.add(id)       — mutates existing Set, no re-render
// Right:  agentRunning.value = new Set([...agentRunning.value, id])
export const agentRunning = signal<Set<number>>(new Set<number>());
// Wrong:  agentLogLines.value[id] = [...]  — mutates existing object, no re-render
// Right:  agentLogLines.value = { ...agentLogLines.value, [id]: lines }
export const agentLogLines = signal<Record<number, string[]>>({});

// Chat / bottom panel state
// activeChatTask: the task currently shown in the ChatPanel (set on card click / modal open)
export const activeChatTask = signal<Task | null>(null);
// bottomPanelTab: which tab is active in the bottom panel
export const bottomPanelTab = signal<'chat' | 'terminal'>('terminal');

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
// Currently selected session name (short name, within active project).
// Set by SessionPanel on click; cleared on project switch; drives QuakeTerminal iframe.
export const activeSession = signal<string | null>(null);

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
  activeSession.value = null;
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
