import { useState } from 'preact/hooks';
import { activeProject, activeSession, sessions, loadSessions } from '../state';
import { createSession, deleteSession } from '../api';
import './SessionPanel.css';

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
    if (activeSession.value === sessionName) activeSession.value = null;
    await loadSessions();
  }

  function handleOpen(sessionName: string) {
    activeSession.value = sessionName;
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
          <div
            key={session.name}
            class={'session-card' + (session.name === activeSession.value ? ' active' : '')}
            onClick={() => handleOpen(session.name)}
          >
            <span class="session-name-label">{session.name}</span>
            <a
              class="session-ext-link"
              href={`/ttyd/?arg=${encodeURIComponent(projectSlug + '_' + session.name)}`}
              target="_blank"
              rel="noopener noreferrer"
              onClick={(e) => e.stopPropagation()}
              title="Open in new tab"
            >
              ↗
            </a>
            <button
              class="session-del-btn"
              onClick={(e) => { e.stopPropagation(); handleDelete(session.name); }}
            >
              ×
            </button>
          </div>
        ))}
      </div>
    </div>
  );
}
