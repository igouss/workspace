import { useState } from 'preact/hooks';
import { activeProject, sessions } from '../state';

/**
 * QuakeTerminal: collapsible/maximizable ttyd terminal panel.
 *
 * Observability:
 *   document.getElementById('terminal-area').className
 *     → 'expanded'            initial state (and after second toggle)
 *     → 'collapsed'           after first toggle
 *     → 'expanded maximized'  after maximize
 *
 * D046: toggle is button-only (no click on the bar itself).
 */
export function QuakeTerminal() {
  const [expanded, setExpanded] = useState(true);
  const [maximized, setMaximized] = useState(false);

  function toggle() {
    setExpanded(prev => !prev);
  }

  function toggleMaximize() {
    setMaximized(prev => !prev);
  }

  // Build CSS class: expanded/collapsed + optional maximized
  const areaClass = [
    expanded ? 'expanded' : 'collapsed',
    maximized ? 'maximized' : '',
  ].filter(Boolean).join(' ');

  // Determine the ttyd iframe src from the active session (if any)
  const project = activeProject.value ?? '';
  const activeSession = sessions.value.find(s => s.attached);
  const ttydSrc = activeSession
    ? `/workspace/ttyd/${encodeURIComponent(project)}/${encodeURIComponent(activeSession.name)}/`
    : '';

  return (
    <div id="terminal-area" class={areaClass}>
      <div id="terminal-bar">
        <span>Terminal</span>
        <div id="terminal-controls">
          <button
            id="terminal-toggle"
            class="toggle-btn"
            type="button"
            onClick={toggle}
            title={expanded ? 'Collapse terminal' : 'Expand terminal'}
          >
            {expanded ? '▼' : '▲'}
          </button>
          <button
            id="terminal-maximize"
            class="toggle-btn"
            type="button"
            onClick={toggleMaximize}
            title={maximized ? 'Restore terminal' : 'Maximize terminal'}
          >
            {maximized ? '⊡' : '⊞'}
          </button>
        </div>
      </div>
      <div id="terminal-wrap">
        {ttydSrc
          ? <iframe id="terminal" src={ttydSrc} title="Terminal" />
          : <div id="terminal-empty-state">No active session — create one in the sidebar</div>
        }
      </div>
    </div>
  );
}
