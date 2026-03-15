import { useEffect } from 'preact/hooks';
import { loadProjects, loadUsers, modalTask } from '../state';
import { Sidebar } from './Sidebar';
import { BoardHeader } from './BoardHeader';
import { KanbanBoard } from './KanbanBoard';
import type { Task } from '../types';

export function App() {
  useEffect(() => {
    loadProjects();
    loadUsers();
  }, []);

  function openModal(t: Task) {
    modalTask.value = t;
  }

  return (
    <div id="app">
      <Sidebar />
      <main id="main">
        <BoardHeader />
        <KanbanBoard onCardClick={openModal} />
      </main>
      <div
        id="modal-overlay"
        style={{ display: modalTask.value ? 'flex' : 'none' }}
        onClick={() => { modalTask.value = null; }}
      >
        <div id="modal" onClick={(e) => e.stopPropagation()}>
          <input id="modal-title" value={modalTask.value?.title ?? ''} readOnly />
          <button id="modal-save">Save</button>
          <button id="modal-close" onClick={() => { modalTask.value = null; }}>✕</button>
        </div>
      </div>
    </div>
  );
}
