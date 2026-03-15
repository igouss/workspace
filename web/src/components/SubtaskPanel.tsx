import { useState } from 'preact/hooks';
import type { Task } from '../types';
import { createTask, updateTask } from '../api';
import { tasks, modalTask, activeProject, loadTasks } from '../state';
import './SubtaskPanel.css';

interface Props {
  task: Task;
  parentId: string;
  onParentChange: (id: string) => void;
}

export function SubtaskPanel({ task, parentId, onParentChange }: Props) {
  const [adding, setAdding] = useState(false);

  const allTasks: Task[] = tasks.value;

  // Subtasks: tasks whose parent_id === this task's id
  const subtasks = allTasks.filter(t => t.parent_id === task.id);

  // Parent picker: exclude self and direct children (cycle guard D032)
  const parentOptions = allTasks.filter(t => t.id !== task.id && t.parent_id !== task.id);

  async function handleAddSubtask() {
    const project = activeProject.value;
    if (!project) return;
    const title = prompt('Subtask title:');
    if (!title) return;

    setAdding(true);
    try {
      // D035: two-step — create then PUT parent_id
      const created = await createTask(project, title);
      await updateTask(project, created.id, { parent_id: task.id });
      await loadTasks();
    } finally {
      setAdding(false);
    }
  }

  return (
    <div class="subtask-panel">
      <div class="ticket-section-label">Subtasks</div>
      <div id="modal-subtasks-list">
        {subtasks.length === 0 ? (
          <span style={{ color: '#666', fontSize: '11px' }}>No subtasks</span>
        ) : (
          subtasks.map(sub => (
            <button
              key={sub.id}
              class="subtask-link"
              type="button"
              onClick={() => { modalTask.value = sub; }}
            >
              {sub.title || '(untitled)'}
            </button>
          ))
        )}
      </div>
      <label class="ticket-field-label">
        Parent
        <select
          id="modal-parent"
          data-original={task.parent_id != null ? String(task.parent_id) : ''}
          value={parentId}
          onChange={(e) => onParentChange((e.target as HTMLSelectElement).value)}
        >
          <option value="">— No parent —</option>
          {parentOptions.map(t => (
            <option key={t.id} value={String(t.id)}>
              {t.title || '(untitled)'}
            </option>
          ))}
        </select>
      </label>
      <button
        id="add-subtask-btn"
        type="button"
        onClick={handleAddSubtask}
        disabled={adding}
      >
        {adding ? 'Adding…' : 'Add Subtask'}
      </button>
    </div>
  );
}
