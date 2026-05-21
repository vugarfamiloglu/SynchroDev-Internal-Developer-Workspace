'use client';

import { useEffect, useState } from 'react';
import Link from 'next/link';
import { CalendarDays, CheckCircle2, Clock, Pause, Play, Target, Timer } from 'lucide-react';
import Header from '@/components/Header';
import { api } from '@/lib/api';
import type { DevDashboard, TimeEntry } from '@/lib/types';
import { formatDate, formatDuration, priorityClass, statusClass, statusLabel } from '@/lib/format';

export default function DevDashboardPage() {
  const [data, setData] = useState<DevDashboard | null>(null);
  const [now, setNow] = useState(Date.now());

  async function load() {
    try { setData(await api.get<DevDashboard>('/api/dev/dashboard')); } catch { /* ignore */ }
  }

  useEffect(() => {
    load();
    const refresh = setInterval(load, 30000);
    const tick = setInterval(() => setNow(Date.now()), 1000);
    return () => { clearInterval(refresh); clearInterval(tick); };
  }, []);

  async function stopTimer(id: string) {
    await api.post(`/api/dev/time-entries/${id}/stop`);
    load();
  }
  async function startTimer(taskId?: string) {
    await api.post('/api/dev/time-entries/start', { task_id: taskId, note: '' });
    load();
  }

  if (!data) {
    return (
      <>
        <Header title="Today" />
        <main className="p-6 text-sm text-slate-500">Loading...</main>
      </>
    );
  }

  return (
    <>
      <Header title="Today" />
      <main className="flex-1 space-y-6 p-6">
        {data.running_timer && (
          <RunningTimer timer={data.running_timer} now={now} onStop={() => stopTimer(data.running_timer!.id)} />
        )}

        <section className="grid gap-4 md:grid-cols-2 lg:grid-cols-4 stagger-fade">
          <Stat icon={<Target className="h-5 w-5 text-brand-400" />} label="Open tasks" value={data.stats.open_tasks} />
          <Stat icon={<CalendarDays className="h-5 w-5 text-red-400" />} label="Overdue"
            value={data.stats.overdue_tasks} accent={data.stats.overdue_tasks > 0 ? 'text-red-400' : ''} />
          <Stat icon={<CheckCircle2 className="h-5 w-5 text-emerald-400" />} label="Done (7d)" value={data.stats.completed_this_week} />
          <Stat icon={<Clock className="h-5 w-5 text-amber-400" />} label="Hours (7d)"
            value={data.stats.hours_this_week.toFixed(1)}
            sub={`today: ${data.stats.hours_today.toFixed(1)}h`} />
        </section>

        <section className="grid gap-4 lg:grid-cols-2">
          <TaskList title="Today" tasks={data.today_tasks} onStart={startTimer} />
          <TaskList title="Upcoming (7 days)" tasks={data.upcoming_tasks} onStart={startTimer} />
        </section>

        <section className="card p-5">
          <h2 className="mb-3 font-display text-base font-semibold">Recent timer entries</h2>
          {data.recent_entries.length === 0 ? (
            <div className="text-sm text-slate-500">Nothing tracked yet.</div>
          ) : (
            <ul className="divide-y divide-slate-800 text-sm">
              {data.recent_entries.map((te) => (
                <li key={te.id} className="flex items-center justify-between py-2">
                  <div>
                    <div className="font-medium">{te.task_title || '(workday)'}</div>
                    <div className="text-xs text-slate-500">{formatDate(te.started_at, 'MMM d, HH:mm')}</div>
                  </div>
                  <span className="font-mono text-sm text-brand-300">{formatDuration(te.duration_seconds)}</span>
                </li>
              ))}
            </ul>
          )}
        </section>
      </main>
    </>
  );
}

function RunningTimer({ timer, now, onStop }: { timer: TimeEntry; now: number; onStop: () => void }) {
  const seconds = Math.floor((now - new Date(timer.started_at).getTime()) / 1000);
  return (
    <div className="card border-emerald-500/40 bg-emerald-500/5 p-5 shadow-glow">
      <div className="flex items-center justify-between">
        <div className="flex items-center gap-3">
          <span className="relative flex h-3 w-3">
            <span className="absolute inline-flex h-full w-full animate-ping rounded-full bg-emerald-400 opacity-75" />
            <span className="relative inline-flex h-3 w-3 rounded-full bg-emerald-500" />
          </span>
          <div>
            <div className="font-display font-semibold">Timer running</div>
            <div className="text-xs text-slate-400">{timer.task_title || 'Workday clock'}</div>
          </div>
        </div>
        <div className="flex items-center gap-3">
          <span className="font-mono text-2xl font-bold tabular-nums text-emerald-300">
            {formatDuration(seconds)}
          </span>
          <button onClick={onStop} className="btn-danger">
            <Pause className="h-4 w-4" /> Stop
          </button>
        </div>
      </div>
    </div>
  );
}

function Stat({ icon, label, value, sub, accent }: {
  icon: React.ReactNode; label: string; value: number | string; sub?: string; accent?: string;
}) {
  return (
    <div className="card p-5">
      <div className="flex items-center gap-2 text-xs font-semibold uppercase tracking-wider text-slate-400">{icon}{label}</div>
      <div className={`mt-2 font-display text-3xl font-bold tabular-nums ${accent ?? ''}`}>{value}</div>
      {sub && <div className="mt-1 text-xs text-slate-500">{sub}</div>}
    </div>
  );
}

function TaskList({ title, tasks, onStart }: { title: string; tasks: any[]; onStart: (id: string) => void }) {
  return (
    <div className="card p-5">
      <h2 className="mb-3 font-display text-base font-semibold">{title}</h2>
      {tasks.length === 0 ? (
        <div className="rounded-lg border border-dashed border-slate-800 p-6 text-center text-sm text-slate-500">
          Nothing here. <Link href="/dashboard/tasks" className="text-brand-400 hover:underline">All my tasks</Link>
        </div>
      ) : (
        <ul className="space-y-2">
          {tasks.map((t) => (
            <li key={t.id} className="rounded-lg border border-slate-800 p-3 hover:border-brand-500/40">
              <div className="flex items-start justify-between gap-2">
                <div className="flex-1">
                  <div className="text-sm font-medium">{t.title}</div>
                  <div className="mt-1 flex flex-wrap items-center gap-2 text-[10px]">
                    <span className="inline-flex items-center gap-1 text-slate-500">
                      <span className="h-1.5 w-1.5 rounded-full" style={{ background: t.project_color }} />
                      {t.project_name}
                    </span>
                    <span className={statusClass(t.status)}>{statusLabel(t.status)}</span>
                    <span className={priorityClass(t.priority)}>{t.priority}</span>
                    {t.due_date && (
                      <span className="text-slate-500">due {formatDate(t.due_date, 'MMM d')}</span>
                    )}
                  </div>
                </div>
                <button onClick={() => onStart(t.id)} className="btn-secondary text-xs">
                  <Play className="h-3 w-3" /> Start
                </button>
              </div>
            </li>
          ))}
        </ul>
      )}
    </div>
  );
}
