import type { Task, TaskStatus } from '../types';
import { activeProject } from '../state';
import { getColumnDragProps } from '../hooks/useDragDrop';
import { TaskCard } from './TaskCard';
import './KanbanColumn.css';

interface Props {
  status: TaskStatus;
  label: string;
  tasks: Task[];
  onCardClick: (t: Task) => void;
}

export function KanbanColumn({ status, label, tasks, onCardClick }: Props) {
  const project = activeProject.value ?? '';
  const colDragProps = getColumnDragProps(status, project);

  return (
    <div
      class="kanban-col"
      data-status={status}
      style={{ display: activeProject.value ? 'flex' : 'none' }}
      {...colDragProps}
    >
      <div class="kanban-col-header">
        <span>{label}</span>
        <span class="col-count">{tasks.length}</span>
      </div>
      {tasks.map(t => (
        <TaskCard key={t.id} task={t} onClick={() => onCardClick(t)} />
      ))}
    </div>
  );
}
