'use client';

import { useEffect, useState } from 'react';
import Link from 'next/link';
import { Activity, ArrowRight, FolderKanban, GitBranch, Trophy, Users } from 'lucide-react';
import { Bar, BarChart, CartesianGrid, ResponsiveContainer, Tooltip, XAxis, YAxis } from 'recharts';
import Header from '@/components/Header';
import { api } from '@/lib/api';
import type { GanttRow, PerformanceRow, Project, User, WorkspaceCard } from '@/lib/types';
import { initials, statusClass, statusLabel } from '@/lib/format';

export default function AdminOverview() {
  const [devs, setDevs] = useState<User[]>([]);
  const [projects, setProjects] = useState<Project[]>([]);
  const [perf, setPerf] = useState<PerformanceRow[]>([]);
  const [workspaces, setWorkspaces] = useState<WorkspaceCard[]>([]);

  useEffect(() => {
    api.get<User[]>('/api/admin/developers').then(setDevs).catch(() => {});
    api.get<Project[]>('/api/admin/projects').then(setProjects).catch(() => {});
    api.get<PerformanceRow[]>('/api/admin/analytics/performance?days=7').then(setPerf).catch(() => {});
    api.get<WorkspaceCard[]>('/api/admin/monitoring/workspaces').then(setWorkspaces).catch(() => {});
  }, []);

  const onlineCount = workspaces.filter(w => w.current_timer != null).length;
  const openProjects = projects.filter(p => p.status === 'in_progress').length;
  const totalCommits = perf.reduce((s, r) => s + r.commits, 0);

  return (
    <>
      <Header title="Admin overview" />
      <main className="flex-1 space-y-6 p-6">
        <section className="grid gap-4 md:grid-cols-2 lg:grid-cols-4 stagger-fade">
          <Stat icon={<Users className="h-5 w-5 text-brand-400" />} label="Developers"
            value={devs.filter(d => d.role === 'developer' && d.is_active).length}
            sub={`${onlineCount} clocked in now`} />
          <Stat icon={<FolderKanban className="h-5 w-5 text-emerald-400" />} label="Active projects"
            value={openProjects} sub={`${projects.length} total`} />
          <Stat icon={<GitBranch className="h-5 w-5 text-violet-400" />} label="Commits (7d)"
            value={totalCommits} sub="across all developers" />
          <Stat icon={<Activity className="h-5 w-5 text-amber-400" />} label="Performance"
            value={perf.reduce((s, r) => s + Math.round(r.hours_logged), 0)}
            sub="total hours logged (7d)" />
        </section>

        <section className="grid gap-4 lg:grid-cols-3">
          <div className="card p-5 lg:col-span-2">
            <div className="mb-3 flex items-center justify-between">
              <h2 className="font-display text-base font-semibold">Hours logged per developer (7d)</h2>
              <Link href="/admin/monitoring" className="text-xs text-brand-400 hover:text-brand-300">View live →</Link>
            </div>
            {perf.length === 0 ? (
              <div className="flex h-60 items-center justify-center text-sm text-slate-500">No data yet.</div>
            ) : (
              <ResponsiveContainer width="100%" height={260}>
                <BarChart data={perf.map(r => ({ name: r.user.full_name, hours: r.hours_logged, commits: r.commits }))}>
                  <CartesianGrid strokeDasharray="3 3" stroke="#374151" opacity={0.2} />
                  <XAxis dataKey="name" tick={{ fontSize: 11, fill: '#94a3b8' }} />
                  <YAxis tick={{ fontSize: 11, fill: '#94a3b8' }} />
                  <Tooltip contentStyle={{ background: '#0f172a', border: '1px solid #1e293b', borderRadius: 8, fontSize: 12 }} />
                  <Bar dataKey="hours" fill="#6366f1" radius={[4, 4, 0, 0]} />
                </BarChart>
              </ResponsiveContainer>
            )}
          </div>

          <div className="card p-5">
            <div className="mb-3 flex items-center justify-between">
              <h2 className="font-display text-base font-semibold">Projects</h2>
              <Link href="/admin/projects" className="text-xs text-brand-400 hover:text-brand-300">All →</Link>
            </div>
            {projects.length === 0 ? (
              <div className="rounded-lg border border-dashed border-slate-800 p-6 text-center text-sm text-slate-500">
                <Link href="/admin/projects" className="text-brand-400 hover:underline">Create your first project</Link>
              </div>
            ) : (
              <ul className="space-y-2">
                {projects.slice(0, 6).map((p) => (
                  <li key={p.id} className="flex items-center gap-2 text-sm">
                    <span className="h-2 w-2 rounded-full" style={{ background: p.color }} />
                    <span className="flex-1 truncate">{p.name}</span>
                    <span className={statusClass(p.status)}>{statusLabel(p.status)}</span>
                  </li>
                ))}
              </ul>
            )}
          </div>
        </section>
      </main>
    </>
  );
}

function Stat({ icon, label, value, sub }: { icon: React.ReactNode; label: string; value: number | string; sub?: string }) {
  return (
    <div className="card p-5">
      <div className="flex items-center gap-2 text-xs font-semibold uppercase tracking-wider text-slate-400">
        {icon}{label}
      </div>
      <div className="mt-2 font-display text-3xl font-bold tabular-nums">{value}</div>
      {sub && <div className="mt-1 text-xs text-slate-500">{sub}</div>}
    </div>
  );
}
