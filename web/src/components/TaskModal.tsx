import { useState, useEffect } from 'preact/hooks';
import { modalTask, activeProject, loadTasks, users } from '../state';
import { updateTask, deleteTask } from '../api';
import type { TaskStatus } from '../types';
import { LabelManager } from './LabelManager';
import './TaskModal.css';
import { SubtaskPanel } from './SubtaskPanel';
import { activeChatTask, bottomPanelTab } from '../state';
import { renderMarkdown } from '../lib/markdown';

export function TaskModal() {
  const task = modalTask.value;

  const [title, setTitle] = useState('');
  const [status, setStatus] = useState<TaskStatus>('planning');
  const [assigneeId, setAssigneeId] = useState('');
  const [dueDate, setDueDate] = useState('');
  const [description, setDescription] = useState('');
  const [selectedLabelIds, setSelectedLabelIds] = useState<number[]>([]);
  const [parentId, setParentId] = useState('');
  const [originalParentId, setOriginalParentId] = useState('');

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
    let cascade = false;
    if (task.child_count > 0) {
      const ok = window.confirm(
        `"${task.title}" has ${task.child_count} child task${task.child_count === 1 ? '' : 's'}. Delete them too?`
      );
      if (!ok) return;
      cascade = true;
    }
    await deleteTask(project, task.id, cascade);
    // Clear chat if active task is the deleted parent or one of its children
    const active = activeChatTask.value;
    if (active && (active.id === task.id || (cascade && active.parent_id === task.id))) {
      activeChatTask.value = null;
    }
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
      <div id="ticket-dialog" onClick={(e) => e.stopPropagation()}>

        <div id="ticket-header">
          {/* #modal-title kept for E2E */}
          <input
            id="modal-title"
            type="text"
            placeholder="Task title"
            value={title}
            onInput={(e) => setTitle((e.target as HTMLInputElement).value)}
          />
          <button id="ticket-close" type="button" onClick={closeModal} aria-label="Close">✕</button>
        </div>

        <div id="ticket-body">

          <div id="ticket-meta">
            <label class="ticket-field-label" htmlFor="ticket-status">
              Status
              <select
                id="ticket-status"
                value={status}
                onChange={(e) => setStatus((e.target as HTMLSelectElement).value as TaskStatus)}
              >
                <option value="planning">Planning</option>
                <option value="in_progress">In Progress</option>
                <option value="testing">Testing</option>
                <option value="done">Done</option>
              </select>
            </label>

            <label class="ticket-field-label" htmlFor="ticket-assignee">
              Assignee
              <select
                id="ticket-assignee"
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
            </label>

            <label class="ticket-field-label" htmlFor="ticket-due-date">
              Due Date
              <input
                id="ticket-due-date"
                type="date"
                value={dueDate}
                onInput={(e) => setDueDate((e.target as HTMLInputElement).value)}
              />
            </label>
          </div>

          <div id="ticket-desc-section">
            <div id="ticket-desc-labels">
              <span class="ticket-section-label">Description</span>
              <span class="ticket-section-label">Preview</span>
            </div>
            <div id="ticket-desc-row">
              <textarea
                id="ticket-desc"
                value={description}
                onInput={(e) => setDescription((e.target as HTMLTextAreaElement).value)}
                rows={6}
              />
              <div
                id="ticket-preview"
                class="gsd-markdown"
                dangerouslySetInnerHTML={{ __html: renderMarkdown(description) }}
              />
            </div>
          </div>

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
            </>
          )}

        </div>

        <div id="ticket-footer">
          {/* #modal-save / #modal-delete kept for E2E */}
          <button id="modal-delete" type="button" onClick={handleDelete}>Delete</button>
          <button
            id="modal-open-chat"
            type="button"
            onClick={() => {
              if (task) {
                activeChatTask.value = task;
                bottomPanelTab.value = 'chat';
                modalTask.value = null;
              }
            }}
          >
            Open Chat ↓
          </button>
          <button id="modal-save" type="button" onClick={handleSave}>Save</button>
        </div>

      </div>
    </div>
  );
}
