import { useState } from 'preact/hooks';
import { activeProject, showArchived, loadTasks } from '../state';
import { createTask } from '../api';
import type { TaskStatus } from '../types';
import './BoardHeader.css';

const STATUS_OPTIONS: { value: TaskStatus; label: string }[] = [
  { value: 'planning',    label: 'Planning'    },
  { value: 'in_progress', label: 'In Progress' },
  { value: 'testing',     label: 'Testing'     },
  { value: 'done',        label: 'Done'        },
];

export function BoardHeader() {
  const [title, setTitle] = useState('');
  const [status, setStatus] = useState<TaskStatus>('planning');

  if (activeProject.value === null) return null;

  async function handleCreate(e: Event) {
    e.preventDefault();
    const trimmed = title.trim();
    if (!trimmed) return;
    await createTask(activeProject.value!, trimmed, status);
    await loadTasks();
    setTitle('');
  }

  async function handleToggle() {
    showArchived.value = !showArchived.value;
    await loadTasks();
  }

  return (
    <div id="board-header">
      <h2 id="board-project-title">{activeProject.value}</h2>
      <button id="archive-toggle" onClick={handleToggle}>
        {showArchived.value ? 'Hide Archived' : 'Show Archived'}
      </button>
      <form id="task-create-form" onSubmit={handleCreate}>
        <input
          id="task-title-input"
          type="text"
          placeholder="Task title"
          autocomplete="off"
          value={title}
          onInput={(e) => setTitle((e.target as HTMLInputElement).value)}
        />
        <select
          id="task-status-select"
          value={status}
          onChange={(e) => setStatus((e.target as HTMLSelectElement).value as TaskStatus)}
        >
          {STATUS_OPTIONS.map(o => (
            <option key={o.value} value={o.value}>{o.label}</option>
          ))}
        </select>
        <button type="submit" id="task-add-btn">Add</button>
      </form>
    </div>
  );
}
