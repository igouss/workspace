import { useEffect, useRef } from 'preact/hooks';
import { useAgentWS } from '../hooks/useAgentWS';
import { activeChatTask, activeProject, agentRunning } from '../state';
import { postComment } from '../api';
import { renderMarkdown } from '../lib/markdown';
import type { Task } from '../types';
import './ChatPanel.css';

// ── MessageBubble ─────────────────────────────────────────────────────────────

interface BubbleProps {
  role: 'user' | 'agent' | 'tool' | 'system';
  content: string;
  pending?: boolean;
}

function MessageBubble({ role, content, pending }: BubbleProps) {
  if (role === 'tool') {
    return (
      <div class="chat-bubble chat-bubble--tool">
        <span class="chat-tool-icon">⚙</span>
        <span class="chat-tool-label"
          dangerouslySetInnerHTML={{ __html: renderMarkdown(content) }}
        />
      </div>
    );
  }

  const html = renderMarkdown(content);
  return (
    <div
      class={`chat-bubble chat-bubble--${role}${pending ? ' chat-bubble--pending' : ''}`}
      dangerouslySetInnerHTML={{ __html: html }}
    />
  );
}

// ── ChatInput ─────────────────────────────────────────────────────────────────

interface ChatInputProps {
  isRunning: boolean;
  onSend: (text: string) => void;
  onAbort: () => void;
}

function ChatInput({ isRunning, onSend, onAbort }: ChatInputProps) {
  const textareaRef = useRef<HTMLTextAreaElement>(null);

  function handleSend() {
    const el = textareaRef.current;
    if (!el) return;
    const text = el.value.trim();
    if (!text) return;
    el.value = '';
    el.style.height = 'auto';
    onSend(text);
  }

  function handleKeyDown(e: KeyboardEvent) {
    if (e.key === 'Enter' && !e.shiftKey) {
      e.preventDefault();
      handleSend();
    }
  }

  function handleInput() {
    const el = textareaRef.current;
    if (!el) return;
    el.style.height = 'auto';
    el.style.height = `${Math.min(el.scrollHeight, 120)}px`;
  }

  return (
    <div class="chat-input-bar">
      <textarea
        ref={textareaRef}
        class="chat-input-textarea"
        placeholder={isRunning ? 'Agent is running…' : 'Message the agent (Enter to send, Shift+Enter for newline)'}
        rows={1}
        disabled={isRunning}
        onKeyDown={handleKeyDown}
        onInput={handleInput}
      />
      <div class="chat-input-actions">
        {isRunning
          ? (
            <button
              class="chat-btn chat-btn--abort"
              type="button"
              onClick={onAbort}
              title="Abort agent"
            >
              ⏹ Abort
            </button>
          )
          : (
            <button
              class="chat-btn chat-btn--send"
              type="button"
              onClick={handleSend}
              title="Send message"
            >
              ↑ Send
            </button>
          )
        }
      </div>
    </div>
  );
}

// ── ChatPanelInner ─────────────────────────────────────────────────────────────

interface InnerProps {
  task: Task;
  project: string;
}

function ChatPanelInner({ task, project }: InnerProps) {
  const { messages, pendingDelta, connected, send } = useAgentWS(project, task.id);
  const sentinelRef = useRef<HTMLDivElement>(null);
  const isRunning = agentRunning.value.has(task.id);

  // Auto-scroll on new messages or pending delta changes
  useEffect(() => {
    sentinelRef.current?.scrollIntoView({ behavior: 'smooth' });
  }, [messages.value, pendingDelta.value]);

  function handleSend(text: string) {
    // Optimistic user bubble
    const userMsg = {
      id: `opt-${Date.now()}`,
      role: 'user' as const,
      content: text,
      comment_type: 'user' as const,
    };
    messages.value = [...messages.value, userMsg];

    // Send over WS
    send({ type: 'prompt', message: text });

    // Persist to DB (fire-and-forget)
    postComment(project, task.id, text, 'user').catch(() => {
      // Non-fatal — WS message still goes through
    });
  }

  function handleAbort() {
    send({ type: 'abort' });
  }

  return (
    <div class="chat-panel-inner">
      {/* Header */}
      <div class="chat-header">
        <span class="chat-header-title" title={task.title}>
          #{task.id} {task.title}
        </span>
        <span
          class={`chat-connection-dot${connected.value ? ' chat-connection-dot--on' : ''}`}
          title={connected.value ? 'Connected' : 'Disconnected'}
        />
      </div>

      {/* Message list */}
      <div class="chat-messages">
        {messages.value.length === 0 && pendingDelta.value === '' && (
          <div class="chat-empty">No messages yet. Start the conversation.</div>
        )}

        {messages.value.map(msg => (
          <MessageBubble
            key={msg.id}
            role={msg.role as 'user' | 'agent' | 'tool' | 'system'}
            content={msg.content}
          />
        ))}

        {pendingDelta.value !== '' && (
          <MessageBubble
            role="agent"
            content={pendingDelta.value}
            pending
          />
        )}

        <div ref={sentinelRef} class="chat-scroll-sentinel" />
      </div>

      {/* Input */}
      <ChatInput
        isRunning={isRunning}
        onSend={handleSend}
        onAbort={handleAbort}
      />
    </div>
  );
}

// ── ChatPanel (public) ────────────────────────────────────────────────────────

/**
 * ChatPanel — renders the chat UI for the currently active task.
 *
 * Reads `activeChatTask` and `activeProject` global signals.
 * If no task is selected, renders an empty/prompt state.
 *
 * Observability:
 *   activeChatTask.value — which task is focused in the chat panel
 *   connected.value (via useAgentWS) — WS health per active task
 *   agentRunning.value.has(taskId) — true while agent processes a prompt
 */
export function ChatPanel() {
  const task = activeChatTask.value;
  const project = activeProject.value;

  if (!task || !project) {
    return (
      <div class="chat-panel chat-panel--empty">
        <div class="chat-empty-state">
          <span class="chat-empty-icon">💬</span>
          <p>Select a task to open the chat</p>
        </div>
      </div>
    );
  }

  return (
    <div class="chat-panel">
      <ChatPanelInner task={task} project={project} />
    </div>
  );
}
