import { activeProject, activeSession } from '../state';
import './TerminalPanel.css';

/** slug: lowercase + replace non-alphanumeric runs with '_' — matches monolith */
function slug(s: string): string {
  return s.toLowerCase().replace(/[^a-z0-9]+/g, '_');
}

/**
 * TerminalPanel — self-contained ttyd terminal window.
 *
 * Lives inside BottomPanel as the "Terminal" tab pane.
 * Session selection: click a session name in SessionPanel to load it here.
 * ttyd runs at /ttyd/ (port 7681 via Caddy), session name passed as ?arg=<fullName>.
 *
 * Sizing: the parent .panel-pane is flex:1; this component fills it via height:100%.
 * When bottomPanelHeight changes, the parent resizes and the iframe follows.
 *
 * #terminal-toggle kept for E2E test compatibility (terminal-toggle.spec.ts).
 *
 * Observability:
 *   activeSession.value — currently loaded session name
 *   activeProject.value — currently active project
 */
export function TerminalPanel() {
  const project = activeProject.value ?? '';
  const session = activeSession.value;
  const ttydSrc = (project && session)
    ? `/ttyd/?arg=${encodeURIComponent(slug(project) + '_' + session)}`
    : '';

  return (
    <div class="terminal-panel" id="terminal-area">
      {ttydSrc
        ? (
          <>
            <div class="terminal-titlebar">
              <div class="terminal-dots">
                <span class="terminal-dot terminal-dot--red" />
                <span class="terminal-dot terminal-dot--yellow" />
                <span class="terminal-dot terminal-dot--green" />
              </div>
              <span class="terminal-titlebar-name">{slug(project)}_{session}</span>
              <a class="terminal-titlebar-link" href={ttydSrc} target="_blank" title="Open in new tab">↗</a>
            </div>
            <iframe
              id="terminal"
              class="terminal-iframe"
              src={ttydSrc}
              title="Terminal"
            />
          </>
        )
        : (
          <div class="terminal-empty-state">
            Select a session in the sidebar
          </div>
        )
      }
    </div>
  );
}
