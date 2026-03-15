import { useState } from 'preact/hooks';
import { activeProject, activeSession } from '../state';
import './QuakeTerminal.css';

/** slug: lowercase + replace non-alphanumeric runs with '_' — matches monolith */
function slug(s: string): string {
  return s.toLowerCase().replace(/[^a-z0-9]+/g, '_');
}

/**
 * QuakeTerminal: collapsible/maximizable ttyd terminal panel.
 *
 * Session selection: click a session name in SessionPanel to load it here.
 * ttyd runs at /ttyd/ (port 7681 via Caddy), session name passed as ?arg=<fullName>.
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

  // Build iframe src: /ttyd/?arg=<projectSlug>_<sessionName>
  // ttyd is served by Caddy at /ttyd/ proxied to localhost:7681 with --base-path /ttyd
  const project = activeProject.value ?? '';
  const session = activeSession.value;
  const ttydSrc = (project && session)
    ? `/ttyd/?arg=${encodeURIComponent(slug(project) + '_' + session)}`
    : '';

  return (
    <div id="terminal-area" class={areaClass}>
      <div id="terminal-bar">
        <span>Terminal{session ? `: ${session}` : ''}</span>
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
          : <div id="terminal-empty-state">Select a session in the sidebar</div>
        }
      </div>
    </div>
  );
}
