'use client';

import { useEffect, useState } from 'react';
import { CalendarDays, Plus, Trash2 } from 'lucide-react';
import Header from '@/components/Header';
import { api } from '@/lib/api';
import type { Project, Task, TaskPriority, TaskStatus, User } from '@/lib/types';
import { formatDate, initials, priorityClass, statusClass, statusLabel } from '@/lib/format';

const STATUSES: TaskStatus[] = ['todo', 'in_progress', 'review', 'done'];
const PRIORITIES: TaskPriority[] = ['low', 'medium', 'high', 'urgent'];

export default function AdminTasksPage() {
  const [tasks, setTasks] = useState<Task[]>([]);
  const [projects, setProjects] = useState<Project[]>([]);
  const [users, setUsers] = useState<User[]>([]);
  const [creating, setCreating] = useState(false);
  const [projectFilter, setProjectFilter] = useState('');
  const [assigneeFilter, setAssigneeFilter] = useState('');

  async function load() {
    const params = new URLSearchParams();
    if (projectFilter) params.set('project', projectFilter);
    if (assigneeFilter) params.set('assignee', assigneeFilter);
    const q = params.toString() ? `?${params.toString()}` : '';
    const [t, p, u] = await Promise.all([
      api.get<Task[]>(`/api/admin/tasks${q}`),
      api.get<Project[]>('/api/admin/projects'),
      api.get<User[]>('/api/admin/developers'),
    ]);
    setTasks(t || []);
    setProjects(p || []);
    setUsers((u || []).filter(x => x.is_active));
  }
  useEffect(() => { load().catch(() => {}); }, [projectFilter, assigneeFilter]);

  async function create(form: TaskForm) {
    await api.post('/api/admin/tasks', {
      project_id: form.projectID,
      title: form.title,
      description: form.description,
      status: form.status,
      priority: form.priority,
      assignee_id: form.assigneeID || undefined,
      due_date: form.dueDate ? new Date(form.dueDate).toISOString() : undefined,
      estimate_hours: form.estimate ? parseFloat(form.estimate) : undefined,
    });
    setCreating(false);
    await load();
  }

  async function remove(t: Task) {
    if (!confirm(`Delete task "${t.title}"?`)) return;
    await api.del(`/api/admin/tasks/${t.id}`);
    await load();
  }

  // Group tasks by status for kanban view.
  const grouped: Record<TaskStatus, Task[]> = { todo: [], in_progress: [], review: [], done: [] };
  for (const t of tasks) grouped[t.status]?.push(t);

  return (
    <>
      <Header title="Tasks" />
      <main className="flex-1 space-y-4 p-6">
        <div className="card flex flex-wrap items-center gap-2 p-3">
          <select className="input w-auto" value={projectFilter} onChange={(e) => setProjectFilter(e.target.value)}>
            <option value="">All projects</option>
            {projects.map((p) => <option key={p.id} value={p.id}>{p.name}</option>)}
          </select>
          <select className="input w-auto" value={assigneeFilter} onChange={(e) => setAssigneeFilter(e.target.value)}>
            <option value="">All assignees</option>
            {users.filter(u => u.role === 'developer').map((u) => <option key={u.id} value={u.id}>{u.full_name}</option>)}
          </select>
          <button onClick={() => setCreating(true)} className="btn-primary ml-auto">
            <Plus className="h-4 w-4" /> New task
          </button>
        </div>

        {creating && (
          <TaskFormCard
            projects={projects} users={users}
            onCancel={() => setCreating(false)}
            onSave={create}
          />
        )}

        <div className="grid gap-3 lg:grid-cols-4">
          {STATUSES.map((status) => (
            <div key={status} className="card p-3">
              <div className="mb-3 flex items-center justify-between px-1">
                <span className={statusClass(status)}>{statusLabel(status)}</span>
                <span className="text-xs text-slate-500">{grouped[status].length}</span>
              </div>
              <ul className="space-y-2">
                {grouped[status].map((t) => (
                  <li key={t.id} className="rounded-lg border border-slate-800 bg-slate-900/40 p-3 text-sm transition-colors hover:border-brand-500/40">
                    <div className="flex items-start justify-between gap-2">
                      <span className="font-medium">{t.title}</span>
                      <button onClick={() => remove(t)} className="text-slate-500 hover:text-red-400">
                        <Trash2 className="h-3.5 w-3.5" />
                      </button>
                    </div>
                    <div className="mt-2 flex flex-wrap items-center gap-2 text-[10px] text-slate-500">
                      <span className="inline-flex items-center gap-1">
                        <span className="h-2 w-2 rounded-full" style={{ background: t.project_color }} />
                        {t.project_name}
                      </span>
                      <span className={priorityClass(t.priority)}>{t.priority}</span>
                      {t.due_date && (
                        <span className="inline-flex items-center gap-0.5">
                          <CalendarDays className="h-3 w-3" /> {formatDate(t.due_date, 'MMM d')}
                        </span>
                      )}
                    </div>
                    {t.assignee_name && (
                      <div className="mt-2 inline-flex items-center gap-1.5 text-xs text-slate-400">
                        <span className="flex h-5 w-5 items-center justify-center rounded-full text-[10px] font-semibold text-white" style={{ backgroundColor: t.assignee_color }}>
                          {initials(t.assignee_name)}
                        </span>
                        {t.assignee_name}
                      </div>
                    )}
                  </li>
                ))}
              </ul>
            </div>
          ))}
        </div>
      </main>
    </>
  );
}

interface TaskForm {
  projectID: string; title: string; description: string;
  status: TaskStatus; priority: TaskPriority; assigneeID: string;
  dueDate: string; estimate: string;
}

function TaskFormCard({ projects, users, onCancel, onSave }: {
  projects: Project[]; users: User[]; onCancel: () => void; onSave: (f: TaskForm) => void;
}) {
  const [form, setForm] = useState<TaskForm>({
    projectID: projects[0]?.id ?? '', title: '', description: '',
    status: 'todo', priority: 'medium', assigneeID: '',
    dueDate: '', estimate: '',
  });
  return (
    <form onSubmit={(e) => { e.preventDefault(); onSave(form); }} className="card space-y-3 p-5">
      <div className="grid gap-3 md:grid-cols-2">
        <div>
          <label className="label">Project</label>
          <select required className="input" value={form.projectID} onChange={(e) => setForm({ ...form, projectID: e.target.value })}>
            <option value="">Select…</option>
            {projects.map((p) => <option key={p.id} value={p.id}>{p.name}</option>)}
          </select>
        </div>
        <div>
          <label className="label">Assignee</label>
          <select className="input" value={form.assigneeID} onChange={(e) => setForm({ ...form, assigneeID: e.target.value })}>
            <option value="">Unassigned</option>
            {users.filter(u => u.role === 'developer').map((u) => <option key={u.id} value={u.id}>{u.full_name}</option>)}
          </select>
        </div>
      </div>
      <div>
        <label className="label">Title</label>
        <input required className="input" value={form.title} onChange={(e) => setForm({ ...form, title: e.target.value })} />
      </div>
      <div>
        <label className="label">Description</label>
        <textarea className="input" rows={2} value={form.description} onChange={(e) => setForm({ ...form, description: e.target.value })} />
      </div>
      <div className="grid gap-3 md:grid-cols-3">
        <div>
          <label className="label">Priority</label>
          <select className="input" value={form.priority} onChange={(e) => setForm({ ...form, priority: e.target.value as TaskPriority })}>
            {PRIORITIES.map((p) => <option key={p}>{p}</option>)}
          </select>
        </div>
        <div>
          <label className="label">Due date</label>
          <input type="date" className="input" value={form.dueDate} onChange={(e) => setForm({ ...form, dueDate: e.target.value })} />
        </div>
        <div>
          <label className="label">Estimate (hours)</label>
          <input type="number" step="0.5" className="input" value={form.estimate} onChange={(e) => setForm({ ...form, estimate: e.target.value })} />
        </div>
      </div>
      <div className="flex justify-end gap-2 border-t border-slate-800 pt-3">
        <button type="button" onClick={onCancel} className="btn-secondary">Cancel</button>
        <button type="submit" className="btn-primary" disabled={!form.projectID || !form.title}>Create task</button>
      </div>
    </form>
  );
}
