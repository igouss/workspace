import { useEffect } from 'preact/hooks';
import { loadProjects, loadUsers, modalTask, activeChatTask, bottomPanelMaximized } from '../state';
import { useSSE } from '../hooks/useSSE';
import { Sidebar } from './Sidebar';
import { BoardHeader } from './BoardHeader';
import { KanbanBoard } from './KanbanBoard';
import { TaskModal } from './TaskModal';
import { GSDViewer } from './GSDViewer';
import { BottomPanel } from './BottomPanel';
import { showGSD } from '../state';
import type { Task } from '../types';
import './App.css';

export function App() {
  useEffect(() => {
    loadProjects();
    loadUsers();
  }, []);

  useSSE();

  function openModal(t: Task) {
    modalTask.value = t;
    activeChatTask.value = t;
  }

  const gsdActive = showGSD.value;
  const panelMaximized = bottomPanelMaximized.value;

  return (
    <div id="app">
      <Sidebar />
      <main id="main">
        {/* Kanban area — hidden when GSD viewer is active or panel is maximized */}
        <div
          id="kanban-area"
          style={{ display: (gsdActive || panelMaximized) ? 'none' : undefined }}
        >
          <BoardHeader />
          <KanbanBoard onCardClick={openModal} />
        </div>
        {/* GSDViewer: full markdown content pane — hidden when panel is maximized */}
        <GSDViewer />
        {/* Bottom panel: resize handle + Chat/Terminal tabs */}
        <BottomPanel />
      </main>
      <TaskModal />
    </div>
  );
}
