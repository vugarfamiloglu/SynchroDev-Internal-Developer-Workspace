'use client';

import { useEffect, useState } from 'react';
import { GitBranch, Plus, Trash2, Users } from 'lucide-react';
import Header from '@/components/Header';
import { api } from '@/lib/api';
import type { Project, ProjectStatus, User } from '@/lib/types';
import { formatDate, statusClass, statusLabel } from '@/lib/format';
import clsx from 'clsx';

const STATUSES: ProjectStatus[] = ['planning', 'in_progress', 'on_hold', 'completed'];
const COLORS = ['#6366f1', '#10b981', '#f59e0b', '#ec4899', '#06b6d4', '#8b5cf6', '#ef4444'];

export default function AdminProjectsPage() {
  const [projects, setProjects] = useState<Project[]>([]);
  const [users, setUsers] = useState<User[]>([]);
  const [editing, setEditing] = useState<Project | null>(null);
  const [creating, setCreating] = useState(false);

  async function load() {
    const [p, u] = await Promise.all([
      api.get<Project[]>('/api/admin/projects'),
      api.get<User[]>('/api/admin/developers'),
    ]);
    setProjects(p || []);
    setUsers((u || []).filter(x => x.is_active));
  }
  useEffect(() => { load().catch(() => {}); }, []);

  async function save(form: ProjectForm) {
    const body = {
      name: form.name,
      description: form.description,
      status: form.status,
      color: form.color,
      start_date: new Date(form.startDate).toISOString(),
      planned_end_date: form.endDate ? new Date(form.endDate).toISOString() : null,
      member_ids: form.memberIds,
      repositories: form.repos.split(',').map(s => s.trim()).filter(Boolean),
    };
    if (form.id) {
      await api.patch(`/api/admin/projects/${form.id}`, body);
    } else {
      await api.post('/api/admin/projects', body);
    }
    setEditing(null); setCreating(false);
    await load();
  }

  async function remove(p: Project) {
    if (!confirm(`Delete project "${p.name}"? All tasks and repo links go with it.`)) return;
    await api.del(`/api/admin/projects/${p.id}`);
    await load();
  }

  return (
    <>
      <Header title="Projects" />
      <main className="flex-1 space-y-4 p-6">
        <div className="flex justify-end">
          <button onClick={() => { setCreating(true); setEditing(null); }} className="btn-primary">
            <Plus className="h-4 w-4" /> New project
          </button>
        </div>

        {(creating || editing) && (
          <ProjectFormCard
            project={editing}
            users={users}
            onCancel={() => { setCreating(false); setEditing(null); }}
            onSave={save}
          />
        )}

        <div className="grid gap-3 md:grid-cols-2 lg:grid-cols-3 stagger-fade">
          {projects.map((p) => (
            <div key={p.id} className="card card-hover p-5">
              <div className="flex items-start justify-between">
                <div className="flex items-start gap-3">
                  <span className="mt-1 h-3 w-3 rounded-full" style={{ background: p.color }} />
                  <div>
                    <h3 className="font-display font-semibold">{p.name}</h3>
                    {p.description && <p className="mt-1 text-xs text-slate-400 line-clamp-2">{p.description}</p>}
                  </div>
                </div>
                <span className={statusClass(p.status)}>{statusLabel(p.status)}</span>
              </div>

              <div className="mt-4 grid grid-cols-2 gap-2 text-xs text-slate-500">
                <div>Start: <span className="text-slate-300">{formatDate(p.start_date)}</span></div>
                <div>End: <span className="text-slate-300">{p.planned_end_date ? formatDate(p.planned_end_date) : '—'}</span></div>
              </div>

              <div className="mt-3 flex items-center gap-4 text-xs">
                <span className="inline-flex items-center gap-1 text-slate-400">
                  <Users className="h-3.5 w-3.5" /> {p.members?.length ?? 0}
                </span>
                <span className="inline-flex items-center gap-1 text-slate-400">
                  <GitBranch className="h-3.5 w-3.5" /> {p.repositories?.length ?? 0}
                </span>
                {p.task_counts && (
                  <span className="ml-auto text-slate-500">
                    {p.task_counts.done}/{p.task_counts.total} tasks done
                  </span>
                )}
              </div>

              <div className="mt-4 flex gap-2 border-t border-slate-800 pt-3">
                <button onClick={() => { setEditing(p); setCreating(false); }} className="btn-secondary text-xs">Edit</button>
                <button onClick={() => remove(p)} className="btn-ghost text-xs text-red-400">
                  <Trash2 className="h-3.5 w-3.5" />
                </button>
              </div>
            </div>
          ))}
          {projects.length === 0 && (
            <div className="card col-span-full p-10 text-center text-sm text-slate-500">
              No projects yet. Click <strong>New project</strong> to start.
            </div>
          )}
        </div>
      </main>
    </>
  );
}

interface ProjectForm {
  id?: string;
  name: string; description: string; status: ProjectStatus; color: string;
  startDate: string; endDate: string; memberIds: string[]; repos: string;
}

function ProjectFormCard({
  project, users, onCancel, onSave,
}: { project: Project | null; users: User[]; onCancel: () => void; onSave: (f: ProjectForm) => void }) {
  const [form, setForm] = useState<ProjectForm>({
    id: project?.id,
    name: project?.name ?? '',
    description: project?.description ?? '',
    status: project?.status ?? 'in_progress',
    color: project?.color ?? COLORS[0],
    startDate: (project?.start_date ?? new Date().toISOString()).slice(0, 10),
    endDate: project?.planned_end_date ? project.planned_end_date.slice(0, 10) : '',
    memberIds: project?.members?.map(m => m.id) ?? [],
    repos: project?.repositories?.map(r => r.full_name).join(', ') ?? '',
  });
  return (
    <form onSubmit={(e) => { e.preventDefault(); onSave(form); }} className="card space-y-4 p-5">
      <div className="grid gap-4 md:grid-cols-2">
        <div>
          <label className="label">Name</label>
          <input required className="input" value={form.name} onChange={(e) => setForm({ ...form, name: e.target.value })} />
        </div>
        <div>
          <label className="label">Status</label>
          <select className="input" value={form.status} onChange={(e) => setForm({ ...form, status: e.target.value as ProjectStatus })}>
            {STATUSES.map((s) => <option key={s} value={s}>{s.replace('_', ' ')}</option>)}
          </select>
        </div>
        <div>
          <label className="label">Start date</label>
          <input type="date" required className="input" value={form.startDate} onChange={(e) => setForm({ ...form, startDate: e.target.value })} />
        </div>
        <div>
          <label className="label">Planned end date</label>
          <input type="date" className="input" value={form.endDate} onChange={(e) => setForm({ ...form, endDate: e.target.value })} />
        </div>
      </div>
      <div>
        <label className="label">Description</label>
        <textarea className="input" rows={2} value={form.description} onChange={(e) => setForm({ ...form, description: e.target.value })} />
      </div>
      <div>
        <label className="label">Color</label>
        <div className="flex gap-2">
          {COLORS.map((c) => (
            <button key={c} type="button" onClick={() => setForm({ ...form, color: c })}
              className={clsx('h-7 w-7 rounded-full ring-2 transition-all',
                form.color === c ? 'ring-white scale-110' : 'ring-transparent')}
              style={{ background: c }} />
          ))}
        </div>
      </div>
      <div>
        <label className="label">Repositories (comma-separated, owner/name)</label>
        <input className="input-mono" value={form.repos} onChange={(e) => setForm({ ...form, repos: e.target.value })}
          placeholder="acme/payments, acme/marketing-site" />
      </div>
      <div>
        <label className="label">Members</label>
        <div className="flex flex-wrap gap-2">
          {users.filter(u => u.role === 'developer').map((u) => {
            const sel = form.memberIds.includes(u.id);
            return (
              <button type="button" key={u.id}
                onClick={() => setForm({
                  ...form,
                  memberIds: sel ? form.memberIds.filter(x => x !== u.id) : [...form.memberIds, u.id],
                })}
                className={clsx(
                  'rounded-full border px-3 py-1 text-xs transition-colors',
                  sel ? 'border-brand-500 bg-brand-500 text-white' : 'border-slate-700 hover:bg-slate-800',
                )}>
                {u.full_name}
              </button>
            );
          })}
        </div>
      </div>
      <div className="flex justify-end gap-2 border-t border-slate-800 pt-3">
        <button type="button" onClick={onCancel} className="btn-secondary">Cancel</button>
        <button type="submit" className="btn-primary">{form.id ? 'Save changes' : 'Create project'}</button>
      </div>
    </form>
  );
}
