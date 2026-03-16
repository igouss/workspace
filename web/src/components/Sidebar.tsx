import { activeProject, projects, showGSD, switchProject, sidebarCollapsed } from '../state';
import { SessionPanel } from './SessionPanel';
import { GSDPanel } from './GSDPanel';
import './Sidebar.css';

export function Sidebar() {
  const collapsed = sidebarCollapsed.value;

  return (
    <aside id="sidebar" class={collapsed ? 'sidebar--collapsed' : undefined}>
      <div id="sidebar-header">
        <span id="app-title">Workspace Manager</span>
        <div id="sidebar-tabs">
          <button
            id="tab-board"
            class={!showGSD.value ? 'active' : ''}
            onClick={() => { showGSD.value = false; }}
          >
            Board
          </button>
          <button
            id="tab-gsd"
            class={showGSD.value ? 'active' : ''}
            onClick={() => { showGSD.value = true; }}
          >
            GSD
          </button>
        </div>
      </div>

      {/* Project list — hidden when GSD tab is active */}
      <div
        id="project-list"
        style={{ display: showGSD.value ? 'none' : undefined }}
      >
        {projects.value.length === 0
          ? <div class="project-empty">No projects found</div>
          : projects.value.map((p) => (
            <div
              key={p.name}
              class={'project-item' + (p.name === activeProject.value ? ' active' : '')}
              data-name={p.name}
              onClick={() => switchProject(p.name)}
            >
              {p.name}
            </div>
          ))
        }
      </div>

      {/* Session panel — hidden when GSD tab is active */}
      {!showGSD.value && <SessionPanel />}

      {/*
        GSD panel — visible when GSD tab is active.
        Must be in Sidebar (not App.tsx) to satisfy gsd-tab E2E which checks
        #gsd-panel visibility alongside #project-list.
      */}
      <div
        id="gsd-panel"
        style={{ display: showGSD.value ? 'block' : 'none' }}
      >
        <GSDPanel />
      </div>

      {/* Collapse toggle */}
      <button
        id="sidebar-collapse-btn"
        type="button"
        onClick={() => { sidebarCollapsed.value = !sidebarCollapsed.value; }}
        title={collapsed ? 'Expand sidebar' : 'Collapse sidebar'}
      >
        {collapsed ? '›' : '‹'}
      </button>
    </aside>
  );
}
