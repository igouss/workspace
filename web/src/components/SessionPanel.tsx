import { useState } from 'preact/hooks';
import { activeProject, sessions, loadSessions } from '../state';
import { createSession, deleteSession } from '../api';

/** slug: lowercase + replace non-alphanumeric runs with '_' — matches monolith */
function slug(s: string): string {
  return s.toLowerCase().replace(/[^a-z0-9]+/g, '_');
}

export function SessionPanel() {
  const [name, setName] = useState('');

  if (activeProject.value === null) return null;

  async function handleSubmit(e: Event) {
    e.preventDefault();
    const trimmed = name.trim();
    if (!trimmed) return;
    await createSession(activeProject.value!, trimmed);
    await loadSessions();
    setName('');
  }

  async function handleDelete(sessionName: string) {
    await deleteSession(activeProject.value!, sessionName);
    await loadSessions();
  }

  const projectSlug = slug(activeProject.value!);

  return (
    <div id="session-panel">
      <div id="session-panel-header">Sessions</div>
      <form id="session-create-form" onSubmit={handleSubmit}>
        <input
          id="session-name-input"
          type="text"
          placeholder="session name"
          autocomplete="off"
          value={name}
          onInput={(e) => setName((e.target as HTMLInputElement).value)}
        />
        <button type="submit">+</button>
      </form>
      <div id="session-list">
        {sessions.value.map((session) => (
          <div key={session.name} class="session-card">
            <a
              class="session-name-label"
              href={`/ttyd/${projectSlug}_${session.name}`}
              target="_blank"
              rel="noopener noreferrer"
            >
              {session.name}
            </a>
            <button
              class="session-del-btn"
              onClick={() => handleDelete(session.name)}
            >
              ×
            </button>
          </div>
        ))}
      </div>
    </div>
  );
}
