import { useEffect } from 'preact/hooks';
import { activeProject, tasks, loadTasks, loadLabels, agentRunning, agentLogLines } from '../state';

/**
 * Opens an EventSource for the active project's events endpoint.
 * Dispatches SSE events to the appropriate state loaders.
 * Closes the old connection before opening a new one on project switch.
 * 2s reconnect timer is cancelled in cleanup to prevent ghost updates.
 *
 * Call once in App.tsx — reads activeProject signal directly.
 */
export function useSSE(): void {
  useEffect(() => {
    const project = activeProject.value;
    if (!project) return;

    let timerId: ReturnType<typeof setTimeout> | null = null;
    let closed = false;

    function connect(): EventSource {
      const src = new EventSource(
        `/workspace/api/projects/${encodeURIComponent(project!)}/events`
      );

      src.onmessage = (e) => {
        try {
          const evt = JSON.parse(e.data) as { type: string; payload?: unknown };
          if (evt.type === 'task_created' || evt.type === 'task_updated') {
            loadTasks();
          } else if (evt.type === 'task_deleted') {
            const p = evt.payload as { id?: number } | undefined;
            if (p?.id !== undefined) {
              tasks.value = tasks.value.filter(t => t.id !== p.id);
            } else {
              loadTasks();
            }
          } else if (evt.type === 'label_created') {
            loadLabels();
          } else if (evt.type === 'agent_log') {
            // payload: { task_id: number; line: string }
            const p = evt.payload as { task_id?: number; line?: string } | undefined;
            if (p?.task_id !== undefined && p.line !== undefined) {
              const existing = agentLogLines.value[p.task_id] ?? [];
              agentLogLines.value = {
                ...agentLogLines.value,
                [p.task_id]: [...existing, p.line],
              };
            }
          } else if (evt.type === 'agent_done') {
            // payload: { task_id: number }
            const p = evt.payload as { task_id?: number } | undefined;
            if (p?.task_id !== undefined) {
              const next = new Set(agentRunning.value);
              next.delete(p.task_id);
              agentRunning.value = next;
            }
          }
        } catch {
          // ignore malformed events
        }
      };

      src.onerror = () => {
        src.close();
        if (!closed) {
          timerId = setTimeout(() => {
            if (!closed) {
              evtSource = connect();
            }
          }, 2000);
        }
      };

      return src;
    }

    let evtSource = connect();

    return () => {
      closed = true;
      evtSource.close();
      if (timerId !== null) {
        clearTimeout(timerId);
        timerId = null;
      }
    };
  // activeProject.value is the dependency — re-run when project changes
  }, [activeProject.value]);
}
