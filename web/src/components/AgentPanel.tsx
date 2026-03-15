import { useState } from 'preact/hooks';
import { activeProject, agentRunning, agentLogLines } from '../state';
import { startAgent, abortAgent } from '../api';
import type { Task } from '../types';
import './AgentPanel.css';

interface Props {
  task: Task;
}

/**
 * AgentPanel: Run/Abort/log UI rendered inside TaskModal.
 *
 * State machine:
 *   idle    → ▶ Run button visible
 *   running → ⟳ Running indicator + Abort button visible
 *
 * Observability:
 *   agentRunning.value.has(task.id)  → true while agent is active
 *   agentLogLines.value[task.id]     → string[] of log lines
 *   TaskCard gains 'card--running' class while running (see TaskCard.tsx)
 */
export function AgentPanel({ task }: Props) {
  const [error, setError] = useState<string | null>(null);
  const project = activeProject.value ?? '';
  const isRunning = agentRunning.value.has(task.id);
  const logLines = agentLogLines.value[task.id] ?? [];

  async function handleRun() {
    if (!project) return;
    setError(null);
    try {
      await startAgent(project, task.id);
      // Replace-not-mutate pattern for signal reactivity
      agentRunning.value = new Set([...agentRunning.value, task.id]);
    } catch (err) {
      setError(String(err));
    }
  }

  async function handleAbort() {
    if (!project) return;
    try {
      await abortAgent(project, task.id);
    } catch {
      // best-effort abort — clear state regardless
    }
    // Clear running state (replace-not-mutate)
    const next = new Set(agentRunning.value);
    next.delete(task.id);
    agentRunning.value = next;
    // Clear log lines for this task
    const next2 = { ...agentLogLines.value };
    delete next2[task.id];
    agentLogLines.value = next2;
  }

  return (
    <div id="agent-panel">
      <div id="agent-controls">
        {!isRunning
          ? (
            <button id="agent-run-btn" type="button" onClick={handleRun}>
              ▶ Run Agent
            </button>
          )
          : (
            <>
              <span id="agent-running-indicator">⟳ Running…</span>
              <button id="agent-abort-btn" type="button" onClick={handleAbort}>
                Abort
              </button>
            </>
          )
        }
      </div>

      {error && <div id="agent-error" style={{ color: '#f66', fontSize: '12px', marginTop: '4px' }}>{error}</div>}

      {logLines.length > 0 && (
        <div id="agent-log">
          {logLines.map((line, i) => (
            <div key={i} class="agent-log-line">{line}</div>
          ))}
        </div>
      )}
    </div>
  );
}
