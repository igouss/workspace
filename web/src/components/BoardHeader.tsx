import { useState } from 'preact/hooks';
import { activeProject, showArchived, loadTasks } from '../state';
import { createTask } from '../api';

export function BoardHeader() {
  const [title, setTitle] = useState('');

  if (activeProject.value === null) return null;

  async function handleCreate(e: Event) {
    e.preventDefault();
    const trimmed = title.trim();
    if (!trimmed) return;
    await createTask(activeProject.value!, trimmed, 'planning');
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
      <form id="task-create-form" onSubmit={handleCreate}>
        <input
          id="task-title-input"
          type="text"
          placeholder="Task title"
          autocomplete="off"
          value={title}
          onInput={(e) => setTitle((e.target as HTMLInputElement).value)}
        />
        <button type="submit">Add</button>
      </form>
      <button id="archive-toggle" onClick={handleToggle}>
        {showArchived.value ? 'Hide Archived' : 'Show Archived'}
      </button>
    </div>
  );
}
