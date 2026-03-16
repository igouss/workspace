import { useEffect } from 'preact/hooks';
import { loadProjects, loadUsers, modalTask, showGSD, activeChatTask, bottomPanelTab } from '../state';
import { useSSE } from '../hooks/useSSE';
import { Sidebar } from './Sidebar';
import { BoardHeader } from './BoardHeader';
import { KanbanBoard } from './KanbanBoard';
import { TaskModal } from './TaskModal';
import { QuakeTerminal } from './QuakeTerminal';
import { GSDViewer } from './GSDViewer';
import { ChatPanel } from './ChatPanel';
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
  const activeTab = bottomPanelTab.value;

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
        {/* Bottom panel: Chat | Terminal tab bar */}
        <div id="bottom-panel">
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
          </div>
          {/* display:none (not conditional rendering) preserves WS + ttyd iframe state */}
          <div id="panel-chat-wrap" style={{ display: activeTab === 'chat' ? undefined : 'none' }}>
            <ChatPanel />
          </div>
          <div id="panel-terminal-wrap" style={{ display: activeTab === 'terminal' ? undefined : 'none' }}>
            <QuakeTerminal />
          </div>
        </div>
      </main>
      <TaskModal />
    </div>
  );
}
