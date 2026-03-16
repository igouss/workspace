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

// Comment — mirrors db.Comment JSON shape from the server
export interface Comment {
  id: number;
  task_id: number;
  author: string;
  role: string;
  body: string;
  comment_type: 'agent' | 'tool' | 'user';
  created_at: string;
}

// ChatMessage — unified representation for the chat UI (seeded from DB + live streaming)
export interface ChatMessage {
  id: number | string;  // DB id for seeded, Date.now() string for live
  role: 'user' | 'agent' | 'tool' | 'system';
  content: string;
  comment_type: 'agent' | 'tool' | 'user' | 'system';
}

// RpcExtensionUIRequest — discriminated union of all extension_ui_request method variants
export type RpcExtensionUIRequest =
  | { type: 'extension_ui_request'; id: string; method: 'select'; title: string; options: string[]; allowMultiple?: boolean }
  | { type: 'extension_ui_request'; id: string; method: 'confirm'; title: string; message: string }
  | { type: 'extension_ui_request'; id: string; method: 'input'; title: string; placeholder?: string }
  | { type: 'extension_ui_request'; id: string; method: 'editor'; title: string; prefill?: string };

// AgentEvent — discriminated union of all WS event types from the server
export type AgentEvent =
  | { type: 'agent_start' }
  | { type: 'agent_end'; success: boolean }
  | { type: 'message_update'; delta: string }
  | { type: 'message_end'; message: { content: Array<{ type: string; text?: string }> } }
  | { type: 'tool_execution_start'; toolName: string; arguments: Record<string, unknown> }
  | { type: 'tool_execution_end'; toolName: string; isError: boolean }
  | RpcExtensionUIRequest;

// ImageContent — base64-encoded image for inclusion in prompt commands
export interface ImageContent {
  type: 'image';
  source: {
    type: 'base64';
    media_type: string;
    data: string; // raw base64, no data: URI prefix
  };
}

// RpcCommand — commands sent from the frontend to the server over WS
export type RpcCommand =
  | { type: 'prompt'; message: string; images?: ImageContent[] }
  | { type: 'abort' }
  | { type: 'extension_ui_response'; id: string; value?: string; values?: string[]; confirmed?: boolean; cancelled?: boolean };
