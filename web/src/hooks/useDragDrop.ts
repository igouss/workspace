import type { Task } from '../types';
import { loadTasks } from '../state';
import { repositionTask } from '../api';

// Module-level drag state — MUST be module-level (not component state, not window properties).
// E2E tests dispatch dragstart on one DOM element and drop on another; the state must survive
// across both calls. Module-level vars are the only correct approach (D047).
let dragId: number | null = null;
let dragSourceStatus: string | null = null;
let dropHalf: 'above' | 'below' = 'above';

function clearDragIndicators(): void {
  document.querySelectorAll('.drag-above, .drag-below').forEach(el => {
    el.classList.remove('drag-above', 'drag-below');
  });
}

function resetDragState(): void {
  dragId = null;
  dragSourceStatus = null;
  dropHalf = 'above';
}

/**
 * Returns event handler props to spread onto a TaskCard div.
 * Enables draggable HTML5 native DnD with module-level state sharing.
 */
export function getCardDragProps(task: Task, project: string) {
  return {
    draggable: true as const,
    'data-status': task.status,

    onDragStart(e: DragEvent) {
      const el = e.currentTarget as HTMLElement;
      dragId = task.id;
      dragSourceStatus = task.status;
      // Use requestAnimationFrame so the drag ghost is captured before the class is added
      requestAnimationFrame(() => el.classList.add('dragging'));
    },

    onDragEnd(e: DragEvent) {
      const el = e.currentTarget as HTMLElement;
      el.classList.remove('dragging');
      clearDragIndicators();
      document.querySelectorAll('.kanban-col').forEach(c => c.classList.remove('drag-over'));
    },

    onDragOver(e: DragEvent) {
      e.preventDefault();
      const el = e.currentTarget as HTMLElement;
      const rect = el.getBoundingClientRect();
      const half: 'above' | 'below' = e.clientY < rect.top + el.offsetHeight / 2 ? 'above' : 'below';
      clearDragIndicators();
      document.querySelectorAll('.kanban-col').forEach(c => c.classList.remove('drag-over'));
      el.classList.add(half === 'above' ? 'drag-above' : 'drag-below');
      dropHalf = half;
    },

    onDragLeave(e: DragEvent) {
      const el = e.currentTarget as HTMLElement;
      el.classList.remove('drag-above', 'drag-below');
    },

    async onDrop(e: DragEvent) {
      // D022: stopPropagation FIRST — prevents column drop handler from also firing
      e.stopPropagation();
      e.preventDefault();

      const el = e.currentTarget as HTMLElement;
      el.classList.remove('drag-above', 'drag-below', 'dragging');
      clearDragIndicators();
      document.querySelectorAll('.kanban-col').forEach(c => c.classList.remove('drag-over'));

      if (dragId === null) return;

      const srcId = dragId;
      const srcStatus = dragSourceStatus;
      const dHalf = dropHalf;

      resetDragState();

      if (srcStatus !== task.status) {
        // Cross-column drop: PATCH /status
        const res = await fetch(
          `/workspace/api/projects/${encodeURIComponent(project)}/tasks/${srcId}/status`,
          {
            method: 'PATCH',
            headers: { 'Content-Type': 'application/json' },
            body: JSON.stringify({ status: task.status }),
          }
        );
        if (!res.ok) {
          console.error(`Failed to update task status: ${res.status} ${res.statusText}`);
          await loadTasks(); // reload to revert optimistic UI
          return;
        }
        await loadTasks();
        return;
      }

      // Same column — reorder via PATCH /position
      if (srcId === task.id) return;

      // Collect all task-cards in this column (no .kanban-cards wrapper in S03)
      const col = el.closest('.kanban-col');
      if (!col) return;
      const colCards = Array.from(col.querySelectorAll('.task-card')) as HTMLElement[];
      const targetIdx = colCards.findIndex(c => parseInt(c.dataset.id ?? '-1', 10) === task.id);

      let beforeId: number | null = null;
      let afterId: number | null = null;

      if (dHalf === 'above') {
        // Insert before target card
        beforeId = targetIdx > 0 ? parseInt(colCards[targetIdx - 1].dataset.id ?? '0', 10) : null;
        afterId = task.id;
      } else {
        // Insert after target card
        beforeId = task.id;
        afterId =
          targetIdx < colCards.length - 1
            ? parseInt(colCards[targetIdx + 1].dataset.id ?? '0', 10)
            : null;
      }

      try {
        await repositionTask(project, srcId, beforeId, afterId);
      } catch (err) {
        console.error('Failed to reposition task:', err);
        await loadTasks(); // reload to revert optimistic UI
        return;
      }
      await loadTasks();
    },
  };
}

/**
 * Returns event handler props to spread onto a KanbanColumn div.
 * Handles drops onto empty column space (card.drop stopPropagation handles card-on-card).
 */
export function getColumnDragProps(status: string, project: string) {
  return {
    onDragOver(e: DragEvent) {
      e.preventDefault();
      const el = e.currentTarget as HTMLElement;
      el.classList.add('drag-over');
    },

    onDragLeave(e: DragEvent) {
      const el = e.currentTarget as HTMLElement;
      // Only remove if leaving the column entirely
      if (!el.contains(e.relatedTarget as Node | null)) {
        el.classList.remove('drag-over');
      }
    },

    async onDrop(e: DragEvent) {
      e.preventDefault();
      const el = e.currentTarget as HTMLElement;
      el.classList.remove('drag-over');

      if (dragId === null) return;
      // Same-column guard: card.drop handles same-column reorders via stopPropagation
      if (dragSourceStatus === status) return;

      const srcId = dragId;
      resetDragState();

      // Cross-column: PATCH /status
      const res = await fetch(
        `/workspace/api/projects/${encodeURIComponent(project)}/tasks/${srcId}/status`,
        {
          method: 'PATCH',
          headers: { 'Content-Type': 'application/json' },
          body: JSON.stringify({ status }),
        }
      );
      if (!res.ok) {
        console.error(`Failed to update task status: ${res.status} ${res.statusText}`);
      }
      await loadTasks();
    },
  };
}

