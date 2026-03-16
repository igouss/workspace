import { bottomPanelTab, bottomPanelHeight, bottomPanelMaximized } from '../state';
import { ChatPanel } from './ChatPanel';
import { TerminalPanel } from './TerminalPanel';
import './BottomPanel.css';

/**
 * BottomPanel — tabbed window container hosting Chat and Terminal.
 *
 * Design principles:
 *   - Chat and Terminal are independent window-like components with their own CSS.
 *   - This component owns only the drag handle, tab bar, and pane switching.
 *   - Both panes stay mounted (display:none when inactive) to preserve WS and iframe state.
 *   - Height is driven by bottomPanelHeight signal (drag resize) unless maximized.
 *   - Maximize expands the panel to fill the full content area (flex:1 override).
 *
 * Observability:
 *   bottomPanelTab.value       — 'chat' | 'terminal'
 *   bottomPanelHeight.value    — panel height in px (used when not maximized)
 *   bottomPanelMaximized.value — true when panel fills the content area
 */
export function BottomPanel() {
  const activeTab = bottomPanelTab.value;
  const maximized = bottomPanelMaximized.value;

  function handleResizeMouseDown(e: MouseEvent) {
    if (maximized) return;
    e.preventDefault();
    const startY = e.clientY;
    const startH = bottomPanelHeight.value;
    function onMove(ev: MouseEvent) {
      const delta = startY - ev.clientY; // drag up → bigger panel
      bottomPanelHeight.value = Math.max(120, Math.min(window.innerHeight - 80, startH + delta));
    }
    function onUp() {
      document.removeEventListener('mousemove', onMove);
      document.removeEventListener('mouseup', onUp);
    }
    document.addEventListener('mousemove', onMove);
    document.addEventListener('mouseup', onUp);
  }

  function toggleMaximize() {
    bottomPanelMaximized.value = !bottomPanelMaximized.value;
  }

  // When maximized: flex:1 fills the column (kanban-area is hidden via flex shrink).
  // When normal: fixed height from signal.
  const panelStyle = maximized
    ? { flex: '1 1 auto', minHeight: '0' }
    : { height: `${bottomPanelHeight.value}px` };

  return (
    <>
      {/* Resize handle — hidden when maximized (no point dragging a full-height panel) */}
      {!maximized && (
        <div class="panel-resize-handle" onMouseDown={handleResizeMouseDown} />
      )}
      <div id="bottom-panel" style={panelStyle}>
        <div id="panel-tabs">
          <button
            class={`panel-tab${activeTab === 'chat' ? ' panel-tab--active' : ''}`}
            type="button"
            onClick={() => { bottomPanelTab.value = 'chat'; }}
          >
            Chat
          </button>
<button
            class={`panel-tab${activeTab === 'terminal' ? ' panel-tab--active' : ''}`}
            type="button"
            onClick={() => { bottomPanelTab.value = 'terminal'; }}
          >
            Terminal
          </button>
          <button
            class="panel-maximize-btn"
            type="button"
            onClick={toggleMaximize}
            title={maximized ? 'Restore panel' : 'Maximize panel'}
          >
            {maximized ? '⊡' : '⊞'}
          </button>
        </div>
        <div class={`panel-pane${activeTab === 'chat' ? '' : ' panel-pane--hidden'}`}>
          <ChatPanel />
        </div>
        <div class={`panel-pane${activeTab === 'terminal' ? '' : ' panel-pane--hidden'}`}>
          <TerminalPanel />
        </div>
      </div>
    </>
  );
}
