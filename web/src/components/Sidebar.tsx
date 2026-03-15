import { activeProject, projects, showGSD, switchProject } from '../state';
import { SessionPanel } from './SessionPanel';

export function Sidebar() {
  return (
    <aside id="sidebar">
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

      <div id="project-list">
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

      <SessionPanel />
    </aside>
  );
}
