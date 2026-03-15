import { useEffect } from 'preact/hooks';
import { loadProjects, loadUsers, modalTask, showGSD } from '../state';
import { useSSE } from '../hooks/useSSE';
import { Sidebar } from './Sidebar';
import { BoardHeader } from './BoardHeader';
import { KanbanBoard } from './KanbanBoard';
import { TaskModal } from './TaskModal';
import { QuakeTerminal } from './QuakeTerminal';
import { GSDViewer } from './GSDViewer';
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
  }

  const gsdActive = showGSD.value;

  return (
    <div id="app">
      <Sidebar />
      <main id="main">
        {/* Kanban area — hidden when GSD viewer is active */}
        <div id="kanban-area" style={{ display: gsdActive ? 'none' : undefined }}>
          <BoardHeader />
          <KanbanBoard onCardClick={openModal} />
        </div>
        {/* GSDViewer: full markdown content pane, shown/hidden via showGSD signal */}
        <GSDViewer />
        {/* QuakeTerminal: collapsible terminal panel at bottom of main area */}
        <QuakeTerminal />
      </main>
      <TaskModal />
    </div>
  );
}
