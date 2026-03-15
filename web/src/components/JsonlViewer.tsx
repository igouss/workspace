/**
 * JsonlViewer: renders GSD activity/session JSONL files as a readable conversation timeline.
 *
 * Record types handled:
 *   session              — session start metadata
 *   model_change         — model/provider switch
 *   thinking_level_change — budget tier change
 *   custom_message       — gsd-auto prompt, async_job_result, etc.
 *   message              — assistant (thinking, text, toolCall) and toolResult turns
 *
 * Observability: data-record-type on each row for easy querySelector filtering.
 */

import { useMemo, useState } from 'preact/hooks';
import './JsonlViewer.css';

// ──────────────────────────────────────────────────────────────
// Types — just enough to navigate the structure without exhaustive coverage
// ──────────────────────────────────────────────────────────────

interface BaseRecord {
  type: string;
  id?: string;
  parentId?: string;
  timestamp?: string;
}

interface SessionRecord extends BaseRecord {
  type: 'session';
  version?: number;
  cwd?: string;
}

interface ModelChangeRecord extends BaseRecord {
  type: 'model_change';
  provider?: string;
  modelId?: string;
}

interface ThinkingLevelRecord extends BaseRecord {
  type: 'thinking_level_change';
  thinkingLevel?: string;
}

interface CustomMessageRecord extends BaseRecord {
  type: 'custom_message';
  customType?: string;
  content?: string;
  display?: string | boolean;
}

interface ContentBlock {
  type: 'thinking' | 'text' | 'toolCall' | 'toolResult' | 'image' | string;
  text?: string;
  thinking?: string;
  name?: string;
  arguments?: Record<string, unknown>;
  toolCallId?: string;
  toolName?: string;
  content?: ContentBlock[] | string;
}

interface ApiMessage {
  role: 'assistant' | 'toolResult' | 'user';
  content: ContentBlock[];
  model?: string;
  usage?: Record<string, number>;
  stopReason?: string;
}

interface MessageRecord extends BaseRecord {
  type: 'message';
  message?: ApiMessage;
}

type AnyRecord = SessionRecord | ModelChangeRecord | ThinkingLevelRecord | CustomMessageRecord | MessageRecord | (BaseRecord & Record<string, unknown>);

// ──────────────────────────────────────────────────────────────
// Parse
// ──────────────────────────────────────────────────────────────

function parseJsonl(raw: string): AnyRecord[] {
  const records: AnyRecord[] = [];
  for (const line of raw.split('\n')) {
    const trimmed = line.trim();
    if (!trimmed) continue;
    try {
      records.push(JSON.parse(trimmed));
    } catch {
      // skip malformed lines silently
    }
  }
  return records;
}

// ──────────────────────────────────────────────────────────────
// Helpers
// ──────────────────────────────────────────────────────────────

function fmtTime(ts?: string): string {
  if (!ts) return '';
  try {
    const d = new Date(ts);
    return d.toLocaleTimeString([], { hour: '2-digit', minute: '2-digit', second: '2-digit' });
  } catch {
    return ts;
  }
}

function truncate(s: string, max: number): string {
  if (s.length <= max) return s;
  return s.slice(0, max) + '…';
}

function argSummary(args: Record<string, unknown>): string {
  const parts: string[] = [];
  for (const [k, v] of Object.entries(args)) {
    let vs = '';
    if (typeof v === 'string') vs = truncate(v, 80);
    else if (typeof v === 'number' || typeof v === 'boolean') vs = String(v);
    else vs = truncate(JSON.stringify(v), 80);
    parts.push(`${k}=${vs}`);
  }
  return parts.join('  ');
}

// ──────────────────────────────────────────────────────────────
// Sub-renderers
// ──────────────────────────────────────────────────────────────

function TimeStamp({ ts }: { ts?: string }) {
  if (!ts) return null;
  return <span class="jl-ts">{fmtTime(ts)}</span>;
}

function CollapseBlock({ label, children, defaultOpen = false }: { label: string; children: preact.ComponentChildren; defaultOpen?: boolean }) {
  const [open, setOpen] = useState(defaultOpen);
  return (
    <div class="jl-collapse">
      <button class="jl-collapse-toggle" onClick={() => setOpen(o => !o)}>
        <span class="jl-collapse-arrow">{open ? '▼' : '▶'}</span>
        {label}
      </button>
      {open && <div class="jl-collapse-body">{children}</div>}
    </div>
  );
}

function ThinkingBlock({ text }: { text: string }) {
  return (
    <CollapseBlock label={`💭 thinking (${text.length} chars)`}>
      <pre class="jl-thinking-pre">{text}</pre>
    </CollapseBlock>
  );
}

function ToolCallBlock({ block }: { block: ContentBlock }) {
  const name = block.name ?? '?';
  const args = block.arguments ?? {};
  const summary = argSummary(args);
  return (
    <CollapseBlock label={`⚙ ${name}  ${truncate(summary, 120)}`}>
      <pre class="jl-tool-pre">{JSON.stringify(args, null, 2)}</pre>
    </CollapseBlock>
  );
}

function ToolResultBlock({ block }: { block: ContentBlock }) {
  const name = block.toolName ?? '';
  const rawContent = block.content;
  let text = '';
  if (typeof rawContent === 'string') {
    text = rawContent;
  } else if (Array.isArray(rawContent)) {
    text = rawContent.map(c => (typeof c === 'string' ? c : c.text ?? JSON.stringify(c))).join('\n');
  }
  const label = name ? `↩ ${name} result` : '↩ tool result';
  return (
    <CollapseBlock label={`${label} (${text.length} chars)`}>
      <pre class="jl-result-pre">{text}</pre>
    </CollapseBlock>
  );
}

function AssistantTurn({ msg }: { msg: ApiMessage }) {
  const blocks = msg.content ?? [];
  return (
    <div class="jl-assistant-turn">
      {blocks.map((b, i) => {
        if (b.type === 'thinking' && b.thinking) {
          return <ThinkingBlock key={i} text={b.thinking} />;
        }
        if (b.type === 'text' && b.text) {
          return <div key={i} class="jl-assistant-text">{b.text}</div>;
        }
        if (b.type === 'toolCall') {
          return <ToolCallBlock key={i} block={b} />;
        }
        return null;
      })}
      {msg.usage && (
        <div class="jl-usage">
          {Object.entries(msg.usage)
            .filter(([, v]) => v > 0)
            .map(([k, v]) => `${k}:${v}`)
            .join('  ')}
        </div>
      )}
    </div>
  );
}

function ToolResultTurn({ msg }: { msg: ApiMessage }) {
  const blocks = msg.content ?? [];
  return (
    <div class="jl-toolresult-turn">
      {blocks.map((b, i) => <ToolResultBlock key={i} block={b} />)}
    </div>
  );
}

// ──────────────────────────────────────────────────────────────
// Record renderers
// ──────────────────────────────────────────────────────────────

function RecordSession({ r }: { r: SessionRecord }) {
  return (
    <div class="jl-record jl-record-meta" data-record-type="session">
      <TimeStamp ts={r.timestamp} />
      <span class="jl-meta-label">session start</span>
      {r.cwd && <span class="jl-meta-value">{r.cwd}</span>}
      {r.version != null && <span class="jl-meta-dim">v{r.version}</span>}
    </div>
  );
}

function RecordModelChange({ r }: { r: ModelChangeRecord }) {
  return (
    <div class="jl-record jl-record-meta" data-record-type="model_change">
      <TimeStamp ts={r.timestamp} />
      <span class="jl-meta-label">model</span>
      <span class="jl-meta-value">{r.provider} / {r.modelId}</span>
    </div>
  );
}

function RecordThinkingLevel({ r }: { r: ThinkingLevelRecord }) {
  return (
    <div class="jl-record jl-record-meta" data-record-type="thinking_level_change">
      <TimeStamp ts={r.timestamp} />
      <span class="jl-meta-label">thinking</span>
      <span class="jl-meta-value">{r.thinkingLevel}</span>
    </div>
  );
}

function RecordCustomMessage({ r }: { r: CustomMessageRecord }) {
  const ct = r.customType ?? 'custom';

  if (ct === 'gsd-auto') {
    // Huge prompt block — collapse by default
    const content = r.content ?? '';
    const firstLine = content.split('\n').find(l => l.trim()) ?? '';
    return (
      <div class="jl-record jl-record-prompt" data-record-type="custom_message" data-custom-type="gsd-auto">
        <TimeStamp ts={r.timestamp} />
        <CollapseBlock label={`📋 gsd-auto prompt — ${truncate(firstLine, 100)}`} defaultOpen={false}>
          <pre class="jl-prompt-pre">{content}</pre>
        </CollapseBlock>
      </div>
    );
  }

  if (ct === 'async_job_result') {
    const content = r.content ?? '';
    const display = typeof r.display === 'string' ? r.display : ct;
    return (
      <div class="jl-record jl-record-job" data-record-type="custom_message" data-custom-type="async_job_result">
        <TimeStamp ts={r.timestamp} />
        <CollapseBlock label={`📦 ${display}`} defaultOpen={true}>
          <pre class="jl-job-pre">{content}</pre>
        </CollapseBlock>
      </div>
    );
  }

  // Generic custom message
  const content = r.content ?? '';
  const display = typeof r.display === 'string' ? r.display : ct;
  return (
    <div class="jl-record jl-record-custom" data-record-type="custom_message">
      <TimeStamp ts={r.timestamp} />
      <CollapseBlock label={`💬 ${display}`}>
        <pre class="jl-custom-pre">{truncate(content, 2000)}</pre>
      </CollapseBlock>
    </div>
  );
}

function RecordMessage({ r }: { r: MessageRecord }) {
  const msg = r.message;
  if (!msg) return null;
  const role = msg.role;

  if (role === 'assistant') {
    return (
      <div class="jl-record jl-record-assistant" data-record-type="message" data-role="assistant">
        <TimeStamp ts={r.timestamp} />
        <div class="jl-role-badge jl-role-assistant">assistant</div>
        <AssistantTurn msg={msg} />
      </div>
    );
  }

  if (role === 'toolResult') {
    return (
      <div class="jl-record jl-record-toolresult" data-record-type="message" data-role="toolResult">
        <TimeStamp ts={r.timestamp} />
        <div class="jl-role-badge jl-role-tool">tool</div>
        <ToolResultTurn msg={msg} />
      </div>
    );
  }

  // Fallback: dump as JSON
  return (
    <div class="jl-record jl-record-unknown" data-record-type="message">
      <TimeStamp ts={r.timestamp} />
      <pre class="jl-unknown-pre">{JSON.stringify(msg, null, 2)}</pre>
    </div>
  );
}

function RecordUnknown({ r }: { r: BaseRecord & Record<string, unknown> }) {
  return (
    <div class="jl-record jl-record-unknown" data-record-type={r.type}>
      <TimeStamp ts={r.timestamp} />
      <CollapseBlock label={`? ${r.type}`}>
        <pre class="jl-unknown-pre">{JSON.stringify(r, null, 2)}</pre>
      </CollapseBlock>
    </div>
  );
}

// ──────────────────────────────────────────────────────────────
// Stats bar
// ──────────────────────────────────────────────────────────────

interface Stats {
  total: number;
  assistantTurns: number;
  toolCalls: number;
  toolResults: number;
  jobs: number;
  thinkingChars: number;
}

function computeStats(records: AnyRecord[]): Stats {
  let assistantTurns = 0, toolCalls = 0, toolResults = 0, jobs = 0, thinkingChars = 0;
  for (const r of records) {
    if (r.type === 'message') {
      const msg = (r as MessageRecord).message;
      if (!msg) continue;
      if (msg.role === 'assistant') {
        assistantTurns++;
        for (const b of msg.content ?? []) {
          if (b.type === 'thinking' && b.thinking) thinkingChars += b.thinking.length;
          if (b.type === 'toolCall') toolCalls++;
        }
      }
      if (msg.role === 'toolResult') toolResults++;
    }
    if (r.type === 'custom_message' && (r as CustomMessageRecord).customType === 'async_job_result') jobs++;
  }
  return { total: records.length, assistantTurns, toolCalls, toolResults, jobs, thinkingChars };
}

function StatsBar({ stats }: { stats: Stats }) {
  return (
    <div class="jl-stats">
      <span title="total records">{stats.total} records</span>
      <span class="jl-stats-sep">·</span>
      <span title="assistant turns">{stats.assistantTurns} turns</span>
      <span class="jl-stats-sep">·</span>
      <span title="tool calls">{stats.toolCalls} tool calls</span>
      <span class="jl-stats-sep">·</span>
      <span title="async jobs">{stats.jobs} jobs</span>
      {stats.thinkingChars > 0 && <>
        <span class="jl-stats-sep">·</span>
        <span title="thinking chars">{(stats.thinkingChars / 1000).toFixed(1)}k thinking</span>
      </>}
    </div>
  );
}

// ──────────────────────────────────────────────────────────────
// Filter bar
// ──────────────────────────────────────────────────────────────

type Filter = 'all' | 'assistant' | 'tools' | 'jobs' | 'meta';

function filterRecords(records: AnyRecord[], f: Filter): AnyRecord[] {
  if (f === 'all') return records;
  return records.filter(r => {
    if (f === 'assistant') return r.type === 'message' && (r as MessageRecord).message?.role === 'assistant';
    if (f === 'tools') return r.type === 'message' && (r as MessageRecord).message?.role === 'toolResult';
    if (f === 'jobs') return r.type === 'custom_message' && (r as CustomMessageRecord).customType === 'async_job_result';
    if (f === 'meta') return ['session', 'model_change', 'thinking_level_change'].includes(r.type);
    return true;
  });
}

// ──────────────────────────────────────────────────────────────
// Main export
// ──────────────────────────────────────────────────────────────

export function JsonlViewer({ content }: { content: string }) {
  const records = useMemo(() => parseJsonl(content), [content]);
  const stats = useMemo(() => computeStats(records), [records]);
  const [filter, setFilter] = useState<Filter>('all');

  const visible = useMemo(() => filterRecords(records, filter), [records, filter]);

  const filters: { id: Filter; label: string }[] = [
    { id: 'all', label: 'All' },
    { id: 'assistant', label: 'Assistant' },
    { id: 'tools', label: 'Tools' },
    { id: 'jobs', label: 'Jobs' },
    { id: 'meta', label: 'Meta' },
  ];

  return (
    <div class="jl-root">
      <div class="jl-header">
        <StatsBar stats={stats} />
        <div class="jl-filters">
          {filters.map(f => (
            <button
              key={f.id}
              class={`jl-filter-btn${filter === f.id ? ' active' : ''}`}
              onClick={() => setFilter(f.id)}
            >
              {f.label}
            </button>
          ))}
        </div>
      </div>
      <div class="jl-records">
        {visible.map((r, i) => {
          const key = (r as BaseRecord).id ?? i;
          switch (r.type) {
            case 'session':           return <RecordSession key={key} r={r as SessionRecord} />;
            case 'model_change':      return <RecordModelChange key={key} r={r as ModelChangeRecord} />;
            case 'thinking_level_change': return <RecordThinkingLevel key={key} r={r as ThinkingLevelRecord} />;
            case 'custom_message':    return <RecordCustomMessage key={key} r={r as CustomMessageRecord} />;
            case 'message':           return <RecordMessage key={key} r={r as MessageRecord} />;
            default:                  return <RecordUnknown key={key} r={r as BaseRecord & Record<string, unknown>} />;
          }
        })}
        {visible.length === 0 && (
          <div class="jl-empty">No records match this filter.</div>
        )}
      </div>
    </div>
  );
}
