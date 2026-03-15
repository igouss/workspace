import type { Task } from '../types';
import { labelTextColor, updateTask } from '../api';
import { activeProject, loadTasks, agentRunning } from '../state';
import { getCardDragProps } from '../hooks/useDragDrop';
import './TaskCard.css';

interface Props {
  task: Task;
  onClick: () => void;
}

export function TaskCard({ task, onClick }: Props) {
  async function handleArchive(e: MouseEvent) {
    e.stopPropagation();
    const project = activeProject.value;
    if (!project) return;
    await updateTask(project, task.id, {
      title: task.title,
      description: task.description || '',
      status: task.status,
      archived: true,
    });
    await loadTasks();
  }

  const project = activeProject.value ?? '';
  const dragProps = getCardDragProps(task, project);
  const isRunning = agentRunning.value.has(task.id);

  return (
    <div
      class={`task-card${task.archived ? ' archived-card' : ''}${isRunning ? ' card--running' : ''}`}
      data-id={String(task.id)}
      onClick={onClick}
      {...dragProps}
    >
      <div class="task-card-title">{task.title}</div>
      <div class="task-card-meta">
        {task.labels.map(l => (
          <span
            key={l.id}
            class="label-chip"
            style={{ background: l.color, color: labelTextColor(l.color) }}
          >
            {l.name}
          </span>
        ))}
        {task.assignee && <span class="label-chip">{task.assignee.name}</span>}
        {task.due_date && <span class="label-chip">{task.due_date}</span>}
        {task.child_count > 0 && (
          <span class="child-count-badge">▸ {task.child_count} subtask(s)</span>
        )}
      </div>
      {task.status === 'done' && !task.archived && (
        <button class="task-archive-btn" onClick={handleArchive}>
          Archive
        </button>
      )}
    </div>
  );
}
