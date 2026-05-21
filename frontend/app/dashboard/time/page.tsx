'use client';

import { useEffect, useState } from 'react';
import { Pause, Play } from 'lucide-react';
import Header from '@/components/Header';
import { api } from '@/lib/api';
import type { Task, TimeEntry } from '@/lib/types';
import { formatDate, formatDuration } from '@/lib/format';

export default function TimeTrackingPage() {
  const [entries, setEntries] = useState<TimeEntry[]>([]);
  const [running, setRunning] = useState<TimeEntry | null>(null);
  const [tasks, setTasks] = useState<Task[]>([]);
  const [selectedTask, setSelectedTask] = useState('');
  const [note, setNote] = useState('');
  const [now, setNow] = useState(Date.now());

  async function load() {
    const [te, t] = await Promise.all([
      api.get<TimeEntry[]>('/api/dev/time-entries?limit=100'),
      api.get<Task[]>('/api/dev/tasks'),
    ]);
    setEntries(te || []);
    setRunning((te || []).find(x => !x.ended_at) ?? null);
    setTasks((t || []).filter(x => x.status !== 'done'));
  }

  useEffect(() => {
    load();
    const tick = setInterval(() => setNow(Date.now()), 1000);
    const refresh = setInterval(load, 30000);
    return () => { clearInterval(tick); clearInterval(refresh); };
  }, []);

  async function startTimer() {
    await api.post('/api/dev/time-entries/start', {
      task_id: selectedTask || undefined,
      note,
    });
    setNote('');
    await load();
  }
  async function stopTimer() {
    if (!running) return;
    await api.post(`/api/dev/time-entries/${running.id}/stop`);
    await load();
  }

  // Aggregate per-day totals for the last 7 days.
  const byDay: Record<string, number> = {};
  const now7 = new Date();
  for (let i = 6; i >= 0; i--) {
    const d = new Date(now7); d.setDate(d.getDate() - i);
    byDay[d.toISOString().slice(0, 10)] = 0;
  }
  for (const te of entries) {
    const day = te.started_at.slice(0, 10);
    if (day in byDay) byDay[day] += te.duration_seconds;
  }
  const maxSec = Math.max(1, ...Object.values(byDay));

  return (
    <>
      <Header title="Time tracking" />
      <main className="flex-1 space-y-6 p-6">
        <section className="card p-5">
          <h2 className="mb-3 font-display text-base font-semibold">Clock in</h2>
          {running ? (
            <div className="flex items-center justify-between rounded-lg border border-emerald-500/40 bg-emerald-500/5 p-4 shadow-glow">
              <div>
                <div className="flex items-center gap-2 text-sm">
                  <span className="relative flex h-2.5 w-2.5">
                    <span className="absolute inline-flex h-full w-full animate-ping rounded-full bg-emerald-400 opacity-75" />
                    <span className="relative inline-flex h-2.5 w-2.5 rounded-full bg-emerald-500" />
                  </span>
                  <span className="font-display font-semibold">Running</span>
                </div>
                <div className="mt-1 text-xs text-slate-400">{running.task_title || 'Workday clock'}</div>
                {running.note && <div className="mt-1 text-xs text-slate-500">{running.note}</div>}
              </div>
              <div className="flex items-center gap-3">
                <span className="font-mono text-2xl font-bold tabular-nums text-emerald-300">
                  {formatDuration(Math.floor((now - new Date(running.started_at).getTime()) / 1000))}
                </span>
                <button onClick={stopTimer} className="btn-danger">
                  <Pause className="h-4 w-4" /> Stop
                </button>
              </div>
            </div>
          ) : (
            <div className="grid gap-3 md:grid-cols-3">
              <div className="md:col-span-1">
                <label className="label">Task (optional)</label>
                <select className="input" value={selectedTask} onChange={(e) => setSelectedTask(e.target.value)}>
                  <option value="">Workday clock</option>
                  {tasks.map((t) => <option key={t.id} value={t.id}>{t.title}</option>)}
                </select>
              </div>
              <div className="md:col-span-2">
                <label className="label">Note (optional)</label>
                <div className="flex gap-2">
                  <input className="input" placeholder="What are you working on?"
                    value={note} onChange={(e) => setNote(e.target.value)} />
                  <button onClick={startTimer} className="btn-primary">
                    <Play className="h-4 w-4" /> Start
                  </button>
                </div>
              </div>
            </div>
          )}
        </section>

        <section className="card p-5">
          <h2 className="mb-3 font-display text-base font-semibold">Last 7 days</h2>
          <div className="space-y-2">
            {Object.entries(byDay).map(([day, secs]) => (
              <div key={day} className="flex items-center gap-3 text-sm">
                <span className="w-24 font-mono text-xs text-slate-500">{day}</span>
                <div className="flex-1">
                  <div className="h-3 rounded bg-slate-800">
                    <div className="h-full rounded bg-gradient-to-r from-brand-500 to-indigo-400 transition-all"
                      style={{ width: `${secs / maxSec * 100}%` }} />
                  </div>
                </div>
                <span className="w-20 text-right font-mono text-xs text-brand-300">{formatDuration(secs)}</span>
              </div>
            ))}
          </div>
        </section>

        <section className="card overflow-hidden">
          <div className="border-b border-slate-800 px-5 py-3">
            <h2 className="font-display text-base font-semibold">All entries</h2>
          </div>
          <table className="w-full text-sm">
            <thead className="bg-slate-800/50 text-left text-[11px] uppercase tracking-wider text-slate-500">
              <tr>
                <th className="px-4 py-3">Started</th>
                <th className="px-4 py-3">Task</th>
                <th className="px-4 py-3">Note</th>
                <th className="px-4 py-3 text-right">Duration</th>
              </tr>
            </thead>
            <tbody className="divide-y divide-slate-800">
              {entries.length === 0 ? (
                <tr><td colSpan={4} className="px-4 py-10 text-center text-slate-500">No entries yet.</td></tr>
              ) : entries.map((te) => (
                <tr key={te.id}>
                  <td className="px-4 py-3 text-xs text-slate-400">{formatDate(te.started_at, 'MMM d, HH:mm')}</td>
                  <td className="px-4 py-3">{te.task_title || <span className="text-slate-500">(workday)</span>}</td>
                  <td className="px-4 py-3 text-xs text-slate-400">{te.note || '—'}</td>
                  <td className="px-4 py-3 text-right font-mono text-brand-300">
                    {te.ended_at ? formatDuration(te.duration_seconds) :
                      <span className="text-emerald-400">running...</span>}
                  </td>
                </tr>
              ))}
            </tbody>
          </table>
        </section>
      </main>
    </>
  );
}
