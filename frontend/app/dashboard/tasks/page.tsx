'use client';

import { useEffect, useState } from 'react';
import { CalendarDays, Play } from 'lucide-react';
import Header from '@/components/Header';
import { api } from '@/lib/api';
import type { Task, TaskStatus } from '@/lib/types';
import { formatDate, priorityClass, statusClass, statusLabel } from '@/lib/format';

const COLS: TaskStatus[] = ['todo', 'in_progress', 'review', 'done'];

export default function MyTasksPage() {
  const [tasks, setTasks] = useState<Task[]>([]);
  const [draggingId, setDraggingId] = useState<string | null>(null);

  async function load() {
    setTasks(await api.get<Task[]>('/api/dev/tasks') || []);
  }
  useEffect(() => { load().catch(() => {}); }, []);

  async function moveTo(id: string, status: TaskStatus) {
    await api.patch(`/api/dev/tasks/${id}/status`, { status });
    await load();
  }
  async function startTimer(taskId: string) {
    await api.post('/api/dev/time-entries/start', { task_id: taskId });
    alert('Timer started.');
  }

  const grouped: Record<TaskStatus, Task[]> = { todo: [], in_progress: [], review: [], done: [] };
  for (const t of tasks) grouped[t.status]?.push(t);

  return (
    <>
      <Header title="My tasks" />
      <main className="flex-1 p-6">
        <div className="grid gap-3 lg:grid-cols-4">
          {COLS.map((status) => (
            <div key={status}
              onDragOver={(e) => { e.preventDefault(); }}
              onDrop={(e) => {
                e.preventDefault();
                if (draggingId) {
                  moveTo(draggingId, status);
                  setDraggingId(null);
                }
              }}
              className="card p-3 transition-colors">
              <div className="mb-3 flex items-center justify-between px-1">
                <span className={statusClass(status)}>{statusLabel(status)}</span>
                <span className="text-xs text-slate-500">{grouped[status].length}</span>
              </div>
              <ul className="space-y-2">
                {grouped[status].map((t) => (
                  <li key={t.id}
                    draggable
                    onDragStart={() => setDraggingId(t.id)}
                    onDragEnd={() => setDraggingId(null)}
                    className="cursor-grab rounded-lg border border-slate-800 bg-slate-900/40 p-3 text-sm transition-all hover:border-brand-500/40 active:cursor-grabbing">
                    <div className="font-medium">{t.title}</div>
                    <div className="mt-2 flex flex-wrap items-center gap-2 text-[10px]">
                      <span className="inline-flex items-center gap-1 text-slate-500">
                        <span className="h-1.5 w-1.5 rounded-full" style={{ background: t.project_color }} />
                        {t.project_name}
                      </span>
                      <span className={priorityClass(t.priority)}>{t.priority}</span>
                      {t.due_date && (
                        <span className="inline-flex items-center gap-0.5 text-slate-500">
                          <CalendarDays className="h-3 w-3" /> {formatDate(t.due_date, 'MMM d')}
                        </span>
                      )}
                    </div>
                    {status !== 'done' && (
                      <button onClick={() => startTimer(t.id)} className="btn-secondary mt-2 w-full text-xs">
                        <Play className="h-3 w-3" /> Start timer
                      </button>
                    )}
                  </li>
                ))}
                {grouped[status].length === 0 && (
                  <li className="rounded-lg border border-dashed border-slate-800 p-4 text-center text-xs text-slate-500">
                    Drop tasks here
                  </li>
                )}
              </ul>
            </div>
          ))}
        </div>
        <p className="mt-4 text-center text-xs text-slate-500">
          Drag a card between columns to update its status.
        </p>
      </main>
    </>
  );
}
