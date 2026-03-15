import { useState, useEffect } from 'preact/hooks';
import { modalTask, activeProject, loadTasks, users } from '../state';
import { updateTask, deleteTask } from '../api';
import type { TaskStatus } from '../types';
import { LabelManager } from './LabelManager';
import { SubtaskPanel } from './SubtaskPanel';
import { AgentPanel } from './AgentPanel';
import { renderMarkdown } from '../lib/markdown';

export function TaskModal() {
  const task = modalTask.value;

  // Local form state
  const [title, setTitle] = useState('');
  const [status, setStatus] = useState<TaskStatus>('planning');
  const [assigneeId, setAssigneeId] = useState('');
  const [dueDate, setDueDate] = useState('');
  const [description, setDescription] = useState('');
  const [selectedLabelIds, setSelectedLabelIds] = useState<number[]>([]);
  // D032: parent picker — track original for cycle-guard diff on save
  const [parentId, setParentId] = useState('');
  const [originalParentId, setOriginalParentId] = useState('');

  // Populate form when modal opens / task changes
  useEffect(() => {
    if (!task) return;
    setTitle(task.title ?? '');
    setStatus(task.status ?? 'planning');
    setAssigneeId(task.assignee ? String(task.assignee.id) : '');
    setDueDate(task.due_date ? task.due_date.slice(0, 10) : '');
    setDescription(task.description ?? '');
    setSelectedLabelIds(task.labels ? task.labels.map(l => l.id) : []);
    const pid = task.parent_id != null ? String(task.parent_id) : '';
    setParentId(pid);
    setOriginalParentId(pid);
  }, [task?.id]);

  // Escape key closes modal
  useEffect(() => {
    function handleKeyDown(e: KeyboardEvent) {
      if (e.key === 'Escape' && modalTask.value) {
        modalTask.value = null;
      }
    }
    document.addEventListener('keydown', handleKeyDown);
    return () => document.removeEventListener('keydown', handleKeyDown);
  }, []);

  function closeModal() {
    modalTask.value = null;
  }

  async function handleSave() {
    const project = activeProject.value;
    if (!project || !task) return;

    const body: Parameters<typeof updateTask>[2] = {
      title,
      description,
      status,
      label_ids: selectedLabelIds,
      assignee_id: assigneeId ? Number(assigneeId) : null,
      due_date: dueDate || null,
    };

    // D032: only include parent_id if it changed from original
    if (parentId !== originalParentId) {
      body.parent_id = parentId ? Number(parentId) : null;
    }

    await updateTask(project, task.id, body);
    await loadTasks();
    modalTask.value = null;
  }

  async function handleDelete() {
    const project = activeProject.value;
    if (!project || !task) return;
    await deleteTask(project, task.id);
    await loadTasks();
    modalTask.value = null;
  }

  const allUsers = users.value;

  // Always in DOM — toBeHidden() requires element to exist with display:none
  return (
    <div
      id="modal-overlay"
      style={{ display: task ? 'flex' : 'none' }}
      onClick={closeModal}
    >
      <div id="modal" onClick={(e) => e.stopPropagation()}>
        <div id="modal-header">
          <input
            id="modal-title"
            type="text"
            value={title}
            onInput={(e) => setTitle((e.target as HTMLInputElement).value)}
          />
          <button id="modal-close" type="button" onClick={closeModal}>✕</button>
        </div>

        <div id="modal-body">
          <div class="modal-field">
            <label htmlFor="modal-status">Status</label>
            <select
              id="modal-status"
              value={status}
              onChange={(e) => setStatus((e.target as HTMLSelectElement).value as TaskStatus)}
            >
              <option value="planning">Planning</option>
              <option value="in_progress">In Progress</option>
              <option value="testing">Testing</option>
              <option value="done">Done</option>
            </select>
          </div>

          <div class="modal-field">
            <label htmlFor="modal-assignee">Assignee</label>
            <select
              id="modal-assignee"
              value={assigneeId}
              onChange={(e) => setAssigneeId((e.target as HTMLSelectElement).value)}
            >
              <option value="">Unassigned</option>
              {allUsers.map(u => (
                <option key={u.id} value={String(u.id)}>
                  {u.name || u.login}
                </option>
              ))}
            </select>
          </div>

          <div class="modal-field">
            <label htmlFor="modal-due-date">Due Date</label>
            <input
              id="modal-due-date"
              type="date"
              value={dueDate}
              onInput={(e) => setDueDate((e.target as HTMLInputElement).value)}
            />
          </div>

          <div class="modal-field">
            <label htmlFor="modal-desc">Description</label>
            <textarea
              id="modal-desc"
              value={description}
              onInput={(e) => setDescription((e.target as HTMLTextAreaElement).value)}
              rows={6}
            />
          </div>

          <div
            id="modal-preview"
            dangerouslySetInnerHTML={{ __html: renderMarkdown(description) }}
          />

          {task && (
            <>
              <LabelManager
                selectedLabelIds={selectedLabelIds}
                onLabelsChange={setSelectedLabelIds}
              />
              <SubtaskPanel
                task={task}
                parentId={parentId}
                onParentChange={setParentId}
              />
              <AgentPanel task={task} />
            </>
          )}
        </div>

        <div id="modal-footer">
          <button id="modal-save" type="button" onClick={handleSave}>Save</button>
          <button id="modal-delete" type="button" onClick={handleDelete}>Delete</button>
        </div>
      </div>
    </div>
  );
}
