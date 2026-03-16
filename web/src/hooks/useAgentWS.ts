import { useEffect, useRef } from 'preact/hooks';
import { signal } from '@preact/signals';
import type { Signal } from '@preact/signals';
import type { ChatMessage, AgentEvent, RpcCommand, RpcExtensionUIRequest, RpcNotifyRequest } from '../types';
import { getComments, } from '../api';
import { agentRunning } from '../state';

// ── Public shape returned by the hook ────────────────────────────────────────

export interface AgentWSHandle {
  /** Accumulated finalized messages (seed from DB + completed agent responses). */
  messages: Signal<ChatMessage[]>;
  /** Streaming delta accumulator for the in-flight agent message bubble. */
  pendingDelta: Signal<string>;
  /** True when the WS connection is open. */
  connected: Signal<boolean>;
  /** Send a command to the agent over WS. */
  send: (cmd: RpcCommand) => void;
  /** Pending extension_ui_request from gsd — null when no widget is active. */
  pendingUIRequest: Signal<RpcExtensionUIRequest | null>;
}

// ── Helper: map Comment to ChatMessage ───────────────────────────────────────

const VALID_ROLES: ReadonlySet<ChatMessage['role']> = new Set(['user', 'agent', 'tool', 'system']);

function commentToMessage(c: {
  id: number;
  role: string;
  body: string;
  comment_type: 'agent' | 'tool' | 'user';
}): ChatMessage {
  const role: ChatMessage['role'] = VALID_ROLES.has(c.role as ChatMessage['role'])
    ? (c.role as ChatMessage['role'])
    : 'user'; // fall back to 'user' for unknown roles from DB
  return {
    id: c.id,
    role,
    content: c.body,
    comment_type: c.comment_type,
  };
}

// ── WS URL builder ────────────────────────────────────────────────────────────

function wsUrl(project: string, taskId: number): string {
  const proto = window.location.protocol === 'https:' ? 'wss:' : 'ws:';
  const host = window.location.host;
  return `${proto}//${host}/workspace/api/projects/${encodeURIComponent(project)}/tasks/${taskId}/agent/ws`;
}

// ── Hook ─────────────────────────────────────────────────────────────────────

/**
 * useAgentWS — one WS connection per (project, taskId) pair.
 *
 * Lifecycle:
 *   1. On mount: load comment history via REST → seed messages signal.
 *   2. Open WS → dispatch incoming events.
 *   3. On WS close: schedule 3s reconnect unless cleanup has already run.
 *   4. On unmount: cancel reconnect, close WS.
 *
 * Signal stability: all signals are created once in refs so they survive
 * re-renders without recreation. The returned handle is stable across renders.
 *
 * agentRunning integration: updates the global agentRunning signal on
 * agent_start / agent_end so TaskCard card--running CSS class keeps working.
 */
export function useAgentWS(projectName: string, taskId: number): AgentWSHandle {
  // Stable signal refs — created once per hook instance, never recreated.
  const messagesRef = useRef<Signal<ChatMessage[]> | null>(null);
  const pendingDeltaRef = useRef<Signal<string> | null>(null);
  const connectedRef = useRef<Signal<boolean> | null>(null);
  const pendingUIRequestRef = useRef<Signal<RpcExtensionUIRequest | null> | null>(null);

  if (messagesRef.current === null) messagesRef.current = signal<ChatMessage[]>([]);
  if (pendingDeltaRef.current === null) pendingDeltaRef.current = signal<string>('');
  if (connectedRef.current === null) connectedRef.current = signal<boolean>(false);
  if (pendingUIRequestRef.current === null) pendingUIRequestRef.current = signal<RpcExtensionUIRequest | null>(null);

  const messages = messagesRef.current;
  const pendingDelta = pendingDeltaRef.current;
  const connected = connectedRef.current;
  const pendingUIRequest = pendingUIRequestRef.current;

  // WS ref — mutable, not reactive
  const wsRef = useRef<WebSocket | null>(null);
  // Pending tool name accumulated between tool_execution_start and tool_execution_end
  const pendingToolNameRef = useRef<string>('');
  // send stable ref — avoids closure over stale ws
  const sendRef = useRef<(cmd: RpcCommand) => void>(() => undefined);

  useEffect(() => {
    let destroyed = false;
    let reconnectTimer: ReturnType<typeof setTimeout> | null = null;

    // ── 1. Seed from REST history ─────────────────────────────────────────────
    getComments(projectName, taskId).then(comments => {
      if (destroyed) return;
      messages.value = comments.map(commentToMessage);
    }).catch(() => {
      // History load failure is non-fatal — chat still works without seed
    });

    // ── 2. WS connect ─────────────────────────────────────────────────────────
    function openWS(): void {
      if (destroyed) return;
      const url = wsUrl(projectName, taskId);
      const ws = new WebSocket(url);
      wsRef.current = ws;

      ws.onopen = () => {
        if (destroyed) { ws.close(); return; }
        connected.value = true;
      };

      ws.onmessage = (evt) => {
        if (destroyed) return;
        let event: AgentEvent;
        try {
          event = JSON.parse(evt.data as string) as AgentEvent;
        } catch {
          return;
        }
        dispatchEvent(event);
      };

      ws.onclose = () => {
        connected.value = false;
        wsRef.current = null;
        if (!destroyed) {
          reconnectTimer = setTimeout(() => {
            reconnectTimer = null;
            if (!destroyed) openWS();
          }, 3000);
        }
      };

      ws.onerror = () => {
        // onerror is always followed by onclose; let onclose handle reconnect
        ws.close();
      };
    }

    // ── 3. Event dispatch ─────────────────────────────────────────────────────
    function dispatchEvent(evt: AgentEvent): void {
      switch (evt.type) {
        case 'agent_start': {
          agentRunning.value = new Set([...agentRunning.value, taskId]);
          break;
        }
        case 'agent_end': {
          const next = new Set(agentRunning.value);
          next.delete(taskId);
          agentRunning.value = next;
          break;
        }
        case 'message_update': {
          if (evt.assistantMessageEvent.type === 'text_delta' && evt.assistantMessageEvent.delta) {
            pendingDelta.value = pendingDelta.value + evt.assistantMessageEvent.delta;
          }
          break;
        }
        case 'message_end': {
          // Only finalize assistant messages — user messages are added optimistically
          if (evt.message.role !== 'assistant') break;
          const content = evt.message.content
            .filter(c => c.type === 'text')
            .map(c => c.text ?? '')
            .join('');
          if (content) {
            const msg: ChatMessage = {
              id: `${Date.now()}-${Math.random()}`,
              role: 'agent',
              content,
              comment_type: 'agent',
            };
            messages.value = [...messages.value, msg];
          }
          pendingDelta.value = '';
          break;
        }
        case 'turn_start':
        case 'turn_end':
        case 'message_start':
        case 'response':
          break;
        case 'tool_execution_start': {
          pendingToolNameRef.current = evt.toolName;
          break;
        }
        case 'tool_execution_end': {
          const toolName = pendingToolNameRef.current || evt.toolName;
          const status = evt.isError ? '❌' : '✅';
          const toolMsg: ChatMessage = {
            id: `tool-${Date.now()}-${Math.random()}`,
            role: 'tool',
            content: `${status} \`${toolName}\``,
            comment_type: 'tool',
          };
          messages.value = [...messages.value, toolMsg];
          pendingToolNameRef.current = '';
          break;
        }
        case 'extension_ui_request': {
          const uiEvt = evt as RpcExtensionUIRequest | RpcNotifyRequest;
          if (uiEvt.method === 'notify') {
            // Fire-and-forget notification — push as system message, don't block UI
            const notifyMsg: ChatMessage = {
              id: `notify-${Date.now()}`,
              role: 'system',
              content: uiEvt.message,
              comment_type: 'system',
            };
            messages.value = [...messages.value, notifyMsg];
          } else {
            pendingUIRequest.value = uiEvt;
          }
          break;
        }
        default:
          break;
      }
    }

    // ── 4. Stable send function ───────────────────────────────────────────────
    sendRef.current = (cmd: RpcCommand) => {
      if (cmd.type === 'extension_ui_response') {
        pendingUIRequest.value = null;
      }
      const ws = wsRef.current;
      if (ws && ws.readyState === WebSocket.OPEN) {
        ws.send(JSON.stringify(cmd));
      }
    };

    openWS();

    return () => {
      destroyed = true;
      if (reconnectTimer !== null) {
        clearTimeout(reconnectTimer);
        reconnectTimer = null;
      }
      const ws = wsRef.current;
      if (ws) {
        ws.onclose = null; // prevent reconnect during cleanup
        ws.close();
        wsRef.current = null;
      }
      connected.value = false;
    };
  // Re-run when (project, taskId) pair changes — intentionally excludes signal refs
  }, [projectName, taskId]);

  return {
    messages,
    pendingDelta,
    connected,
    send: (cmd: RpcCommand) => sendRef.current(cmd),
    pendingUIRequest,
  };
}
