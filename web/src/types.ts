// Wire types — mirror server.go JSON shapes exactly.
// Do not add any fields that don't exist in the server response.

export type TaskStatus = 'planning' | 'in_progress' | 'testing' | 'done';

export interface User {
  id: number;
  login: string;
  name: string;
}

export interface Label {
  id: number;
  project_id: number;
  name: string;
  color: string;
}

export interface Task {
  id: number;
  project_id: number;
  title: string;
  description: string;
  status: TaskStatus;
  position: number;
  assignee: User | null;
  due_date: string | null;
  created_by: number | null;
  created_at: number;
  updated_at: number;
  labels: Label[];
  parent_id: number | null;
  archived: boolean;
  child_count: number;
}

export interface Project {
  name: string;
  path: string;
  active: boolean;
}

export interface Session {
  name: string;
  created: number;
  attached: boolean;
  cwd?: string;
}

export interface TreeNode {
  name: string;
  path: string;
  type: 'file' | 'dir';
  children?: TreeNode[];
}

export interface GSDSlice {
  id: string;
  name: string;
  done: boolean;
}

export interface GSDMilestone {
  id: string;
  title: string;
  slices: GSDSlice[];
}

export interface GSDStructure {
  milestones: GSDMilestone[];
}
