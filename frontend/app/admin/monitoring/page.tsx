'use client';

import { useEffect, useState } from 'react';
import { CircleDot, GitCommit, GitPullRequest, Timer } from 'lucide-react';
import Header from '@/components/Header';
import { api } from '@/lib/api';
import type { GanttRow, WorkspaceCard } from '@/lib/types';
import { formatDate, initials, statusClass, statusLabel } from '@/lib/format';

export default function MonitoringPage() {
  const [cards, setCards] = useState<WorkspaceCard[]>([]);
  const [gantt, setGantt] = useState<GanttRow[]>([]);

  useEffect(() => {
    const load = () => {
      api.get<WorkspaceCard[]>('/api/admin/monitoring/workspaces').then(setCards).catch(() => {});
      api.get<GanttRow[]>('/api/admin/analytics/gantt').then(setGantt).catch(() => {});
    };
    load();
    const t = setInterval(load, 20000);
    return () => clearInterval(t);
  }, []);

  return (
    <>
      <Header title="Live monitoring" />
      <main className="flex-1 space-y-6 p-6">
        <section>
          <h2 className="mb-3 font-display text-base font-semibold">Project timeline (Gantt)</h2>
          <Gantt rows={gantt} />
        </section>

        <section>
          <h2 className="mb-3 font-display text-base font-semibold">Live developer workspaces</h2>
          {cards.length === 0 ? (
            <div className="card p-10 text-center text-sm text-slate-500">No active developers.</div>
          ) : (
            <div className="grid gap-3 md:grid-cols-2 lg:grid-cols-3 stagger-fade">
              {cards.map((c) => <WorkspaceCardView key={c.user.id} card={c} />)}
            </div>
          )}
        </section>
      </main>
    </>
  );
}

function Gantt({ rows }: { rows: GanttRow[] }) {
  if (rows.length === 0) {
    return <div className="card p-10 text-center text-sm text-slate-500">No project timeline data yet.</div>;
  }
  // Compute the date range across all rows.
  const minTime = Math.min(...rows.map(r => new Date(r.start).getTime()));
  const maxTime = Math.max(...rows.map(r => new Date(r.end).getTime()));
  const totalSpan = Math.max(1, maxTime - minTime);

  // Today marker.
  const now = Date.now();
  const todayPct = Math.max(0, Math.min(100, (now - minTime) / totalSpan * 100));

  return (
    <div className="card overflow-x-auto p-5">
      <div className="relative min-w-[760px]">
        {/* Today line */}
        <div className="pointer-events-none absolute top-0 bottom-0 w-px bg-brand-500/40"
          style={{ left: `${todayPct}%` }} />
        <div className="pointer-events-none absolute -top-2 -translate-x-1/2 rounded bg-brand-500 px-1.5 py-0.5 text-[10px] font-semibold text-white"
          style={{ left: `${todayPct}%` }}>TODAY</div>

        <div className="mt-6 space-y-2">
          {rows.map((r) => {
            const start = new Date(r.start).getTime();
            const end = new Date(r.end).getTime();
            const leftPct = (start - minTime) / totalSpan * 100;
            const widthPct = (end - start) / totalSpan * 100;
            return (
              <div key={r.id} className="grid grid-cols-[160px_1fr] items-center gap-3 text-sm">
                <div className="truncate">
                  <div className="flex items-center gap-1.5 font-medium">
                    <span className="h-2 w-2 rounded-full" style={{ background: r.color }} />
                    {r.name}
                  </div>
                  <div className="text-[10px] uppercase text-slate-500">{statusLabel(r.status)}</div>
                </div>
                <div className="relative h-8 rounded-lg bg-slate-800/40">
                  <div className="absolute top-0 bottom-0 rounded-lg overflow-hidden"
                    style={{ left: `${leftPct}%`, width: `${Math.max(2, widthPct)}%`, backgroundColor: r.color + '40' }}>
                    <div className="h-full" style={{
                      width: `${r.progress_pct}%`, backgroundColor: r.color,
                    }} />
                    <div className="absolute inset-0 flex items-center justify-center text-[10px] font-mono text-white">
                      {Math.round(r.progress_pct)}%
                    </div>
                  </div>
                </div>
              </div>
            );
          })}
        </div>
        <div className="mt-6 flex justify-between text-[10px] text-slate-500">
          <span>{formatDate(new Date(minTime).toISOString())}</span>
          <span>{formatDate(new Date(maxTime).toISOString())}</span>
        </div>
      </div>
    </div>
  );
}

function WorkspaceCardView({ card }: { card: WorkspaceCard }) {
  return (
    <div className="card p-5">
      <div className="flex items-center gap-3">
        <span className="flex h-10 w-10 items-center justify-center rounded-full text-sm font-semibold text-white" style={{ backgroundColor: card.user.color }}>
          {initials(card.user.full_name)}
        </span>
        <div className="flex-1">
          <div className="font-medium">{card.user.full_name}</div>
          <div className="text-xs text-slate-500">{card.user.email}</div>
        </div>
        {card.current_timer && (
          <span className="inline-flex items-center gap-1 rounded-full bg-emerald-500/15 px-2 py-0.5 text-[10px] font-semibold text-emerald-300 ring-1 ring-emerald-500/40">
            <span className="h-1.5 w-1.5 rounded-full bg-emerald-400 animate-pulse" /> CLOCKED IN
          </span>
        )}
      </div>

      <div className="mt-4 grid grid-cols-3 gap-2 text-center text-xs">
        <Cell label="Active tasks" value={card.active_tasks} />
        <Cell label="Overdue" value={card.overdue_tasks} accent={card.overdue_tasks > 0 ? 'text-red-400' : ''} />
        <Cell label="Hrs / 7d" value={card.hours_this_week.toFixed(1)} />
      </div>

      {card.github_activity && (
        <div className="mt-4 rounded-lg border border-slate-800 bg-slate-900/40 p-3">
          <div className="mb-2 text-[10px] uppercase tracking-wider text-slate-500">GitHub · last 7 days</div>
          <div className="flex flex-wrap gap-3 text-xs text-slate-400">
            <span className="inline-flex items-center gap-1"><GitCommit className="h-3 w-3" /> {card.github_activity.commits} commits</span>
            <span className="inline-flex items-center gap-1"><GitPullRequest className="h-3 w-3" /> {card.github_activity.prs_merged} merged</span>
            <span className="inline-flex items-center gap-1"><CircleDot className="h-3 w-3" /> {card.github_activity.prs_opened} opened</span>
          </div>
        </div>
      )}
    </div>
  );
}

function Cell({ label, value, accent }: { label: string; value: number | string; accent?: string }) {
  return (
    <div className="rounded-lg border border-slate-800 p-2">
      <div className={`font-display text-lg font-bold ${accent ?? ''}`}>{value}</div>
      <div className="text-[10px] uppercase text-slate-500">{label}</div>
    </div>
  );
}
