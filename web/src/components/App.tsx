import { useEffect } from 'preact/hooks';
import { loadProjects, loadUsers, modalTask } from '../state';
import { useSSE } from '../hooks/useSSE';
import { Sidebar } from './Sidebar';
import { BoardHeader } from './BoardHeader';
import { KanbanBoard } from './KanbanBoard';
import { TaskModal } from './TaskModal';
import { QuakeTerminal } from './QuakeTerminal';
import { GSDViewer } from './GSDViewer';
import type { Task } from '../types';

export function App() {
  useEffect(() => {
    loadProjects();
    loadUsers();
  }, []);

  useSSE();

  function openModal(t: Task) {
    modalTask.value = t;
  }

  return (
    <div id="app">
      <Sidebar />
      <main id="main">
        <BoardHeader />
        <KanbanBoard onCardClick={openModal} />
        {/* GSDViewer: full markdown content pane, shown/hidden via showGSD signal */}
        <GSDViewer />
      </main>
      {/* QuakeTerminal: collapsible terminal panel below main */}
      <QuakeTerminal />
      <TaskModal />
    </div>
  );
}
