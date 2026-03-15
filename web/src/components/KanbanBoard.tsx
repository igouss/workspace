import type { Task, TaskStatus } from '../types';
import { tasks, showArchived } from '../state';
import { KanbanColumn } from './KanbanColumn';
import './KanbanBoard.css';

const COLUMNS: { status: TaskStatus; label: string }[] = [
  { status: 'planning', label: 'Planning' },
  { status: 'in_progress', label: 'In Progress' },
  { status: 'testing', label: 'Testing' },
  { status: 'done', label: 'Done' },
];

interface Props {
  onCardClick: (t: Task) => void;
}

export function KanbanBoard({ onCardClick }: Props) {
  const all = tasks.value;
  return (
    <div id="kanban-area">
      <div id="kanban-board">
        {COLUMNS.map(col => {
          const colTasks = all.filter(
            t => t.status === col.status && (showArchived.value || !t.archived)
          );
          return (
            <KanbanColumn
              key={col.status}
              status={col.status}
              label={col.label}
              tasks={colTasks}
              onCardClick={onCardClick}
            />
          );
        })}
      </div>
    </div>
  );
}
