import { useEffect, useRef } from 'preact/hooks';
import { useSignal, signal } from '@preact/signals';
import { useAgentWS } from '../hooks/useAgentWS';
import { activeChatTask, activeProject, agentRunning } from '../state';
import { postComment } from '../api';
import { renderMarkdown } from '../lib/markdown';
import type { Task, RpcExtensionUIRequest, RpcCommand, ImageContent } from '../types';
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
  blocked?: boolean;
  onSend: (text: string, images?: ImageContent[]) => void;
  onAbort: () => void;
}

function ChatInput({ isRunning, blocked, onSend, onAbort }: ChatInputProps) {
  const textareaRef = useRef<HTMLTextAreaElement>(null);
  const imagesRef = useRef(signal<ImageContent[]>([]));

  function handleSend() {
    const el = textareaRef.current;
    if (!el) return;
    const text = el.value.trim();
    if (!text && imagesRef.current.value.length === 0) return;
    el.value = '';
    el.style.height = 'auto';
    const imgs = imagesRef.current.value;
    imagesRef.current.value = [];
    onSend(text, imgs.length > 0 ? imgs : undefined);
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

  function handlePaste(e: ClipboardEvent) {
    const items = e.clipboardData?.items;
    if (!items) return;
    for (let i = 0; i < items.length; i++) {
      const item = items[i];
      if (!item.type.startsWith('image/')) continue;
      e.preventDefault();
      const blob = item.getAsFile();
      if (!blob) continue;
      const mediaType = item.type;
      const reader = new FileReader();
      reader.onload = () => {
        const dataUrl = reader.result as string;
        const data = dataUrl.split(',')[1];
        const img: ImageContent = { type: 'image', source: { type: 'base64', media_type: mediaType, data } };
        imagesRef.current.value = [...imagesRef.current.value, img];
      };
      reader.readAsDataURL(blob);
    }
  }

  return (
    <div class="chat-input-bar">
      {imagesRef.current.value.length > 0 && (
        <div class="chat-image-preview">
          {imagesRef.current.value.map((img, idx) => (
            <div class="chat-image-thumb" key={idx}>
              <img src={`data:${img.source.media_type};base64,${img.source.data}`} alt="paste" />
              <button class="chat-image-remove" type="button" onClick={() => {
                imagesRef.current.value = imagesRef.current.value.filter((_, i) => i !== idx);
              }}>×</button>
            </div>
          ))}
        </div>
      )}
      <textarea
        ref={textareaRef}
        class="chat-input-textarea"
        placeholder={isRunning ? 'Agent is running…' : 'Message the agent (Enter to send, Shift+Enter for newline)'}
        rows={1}
        disabled={isRunning || !!blocked}
        onKeyDown={handleKeyDown}
        onInput={handleInput}
        onPaste={handlePaste}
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

// ── PromptWidget ──────────────────────────────────────────────────────────────

interface PromptWidgetProps {
  request: RpcExtensionUIRequest;
  onRespond: (cmd: RpcCommand) => void;
}

function PromptWidget({ request, onRespond }: PromptWidgetProps) {
  function cancel() {
    onRespond({ type: 'extension_ui_response', id: request.id, cancelled: true });
  }

  if (request.method === 'select') {
    if (request.allowMultiple) {
      // Checkboxes + Submit
      const selected = useSignal<string[]>([]);
      function toggleOption(opt: string) {
        const current = selected.value;
        selected.value = current.includes(opt)
          ? current.filter(v => v !== opt)
          : [...current, opt];
      }
      function submit() {
        onRespond({ type: 'extension_ui_response', id: request.id, values: selected.value });
      }
      return (
        <div class="prompt-widget prompt-widget--select">
          <h4>{request.title}</h4>
          <div class="prompt-widget-options">
            {request.options.map(opt => (
              <label key={opt}>
                <input
                  type="checkbox"
                  checked={selected.value.includes(opt)}
                  onChange={() => toggleOption(opt)}
                />
                {opt}
              </label>
            ))}
          </div>
          <div class="prompt-widget-actions">
            <button class="prompt-widget-btn" type="button" onClick={submit}>Submit</button>
            <button class="prompt-widget-cancel" type="button" onClick={cancel}>Cancel</button>
          </div>
        </div>
      );
    }
    // Radio buttons — single select
    return (
      <div class="prompt-widget prompt-widget--select">
        <h4>{request.title}</h4>
        <div class="prompt-widget-options">
          {request.options.map(opt => (
            <label key={opt}>
              <input
                type="radio"
                name={`pw-${request.id}`}
                onChange={() => onRespond({ type: 'extension_ui_response', id: request.id, value: opt })}
              />
              {opt}
            </label>
          ))}
        </div>
        <div class="prompt-widget-actions">
          <button class="prompt-widget-cancel" type="button" onClick={cancel}>Cancel</button>
        </div>
      </div>
    );
  }

  if (request.method === 'confirm') {
    return (
      <div class="prompt-widget prompt-widget--confirm">
        <h4>{request.title}</h4>
        <p>{request.message}</p>
        <div class="prompt-widget-actions">
          <button
            class="prompt-widget-btn"
            type="button"
            onClick={() => onRespond({ type: 'extension_ui_response', id: request.id, confirmed: true })}
          >
            Yes
          </button>
          <button
            class="prompt-widget-btn prompt-widget-btn--confirm-no"
            type="button"
            onClick={() => onRespond({ type: 'extension_ui_response', id: request.id, confirmed: false })}
          >
            No
          </button>
          <button class="prompt-widget-cancel" type="button" onClick={cancel}>Cancel</button>
        </div>
      </div>
    );
  }

  if (request.method === 'input') {
    const inputVal = useSignal('');
    return (
      <div class="prompt-widget prompt-widget--input">
        <h4>{request.title}</h4>
        <input
          class="prompt-widget-input"
          type="text"
          placeholder={request.placeholder ?? ''}
          value={inputVal.value}
          onInput={(e) => { inputVal.value = (e.target as HTMLInputElement).value; }}
        />
        <div class="prompt-widget-actions">
          <button
            class="prompt-widget-btn"
            type="button"
            onClick={() => onRespond({ type: 'extension_ui_response', id: request.id, value: inputVal.value })}
          >
            Submit
          </button>
          <button class="prompt-widget-cancel" type="button" onClick={cancel}>Cancel</button>
        </div>
      </div>
    );
  }

  // editor
  const editorVal = useSignal(request.prefill ?? '');
  return (
    <div class="prompt-widget prompt-widget--editor">
      <h4>{request.title}</h4>
      <textarea
        class="prompt-widget-textarea"
        value={editorVal.value}
        onInput={(e) => { editorVal.value = (e.target as HTMLTextAreaElement).value; }}
      />
      <div class="prompt-widget-actions">
        <button
          class="prompt-widget-btn"
          type="button"
          onClick={() => onRespond({ type: 'extension_ui_response', id: request.id, value: editorVal.value })}
        >
          Submit
        </button>
        <button class="prompt-widget-cancel" type="button" onClick={cancel}>Cancel</button>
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
  const { messages, pendingDelta, connected, send, pendingUIRequest } = useAgentWS(project, task.id);
  const sentinelRef = useRef<HTMLDivElement>(null);
  const isRunning = agentRunning.value.has(task.id);

  // Auto-scroll on new messages or pending delta changes
  useEffect(() => {
    sentinelRef.current?.scrollIntoView({ behavior: 'smooth' });
  }, [messages.value, pendingDelta.value]);

  function handleSend(text: string, images?: ImageContent[]) {
    // Optimistic user bubble
    const userMsg = {
      id: `opt-${Date.now()}`,
      role: 'user' as const,
      content: text,
      comment_type: 'user' as const,
    };
    messages.value = [...messages.value, userMsg];

    // Send over WS
    send({ type: 'prompt', message: text, ...(images && images.length > 0 ? { images } : {}) });

    // Persist to DB (fire-and-forget)
    postComment(project, task.id, text, 'user').catch(() => {
      // Non-fatal — WS message still goes through
    });
  }

  function handleAbort() {
    send({ type: 'abort' });
  }

  function handleRespond(cmd: RpcCommand) {
    send(cmd);  // send() already clears pendingUIRequest.value for extension_ui_response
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

      {/* Prompt widget — shown when gsd sends extension_ui_request */}
      {pendingUIRequest.value && (
        <PromptWidget request={pendingUIRequest.value} onRespond={handleRespond} />
      )}

      {/* Input */}
      <ChatInput
        isRunning={isRunning}
        blocked={pendingUIRequest.value !== null}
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
