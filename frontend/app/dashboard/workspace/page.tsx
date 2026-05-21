'use client';

import { useEffect, useState } from 'react';
import Link from 'next/link';
import { ExternalLink, GitBranch, GitCommit, GitPullRequest } from 'lucide-react';
import Header from '@/components/Header';
import { api } from '@/lib/api';
import type { WorkspaceProject } from '@/lib/types';
import { statusClass, statusLabel, timeAgo } from '@/lib/format';

export default function WorkspacePage() {
  const [projects, setProjects] = useState<WorkspaceProject[]>([]);

  useEffect(() => {
    api.get<WorkspaceProject[]>('/api/dev/workspace').then(setProjects).catch(() => {});
  }, []);

  return (
    <>
      <Header title="My workspace" />
      <main className="flex-1 space-y-6 p-6">
        {projects.length === 0 ? (
          <div className="card p-10 text-center text-sm text-slate-500">
            No active projects assigned yet. Your admin will add you to one.
          </div>
        ) : (
          projects.map((wp) => (
            <section key={wp.project.id} className="card p-6 animate-fade-in">
              <div className="mb-4 flex items-start justify-between">
                <div className="flex items-start gap-3">
                  <span className="mt-1 h-3 w-3 rounded-full" style={{ background: wp.project.color }} />
                  <div>
                    <h2 className="font-display text-xl font-semibold">{wp.project.name}</h2>
                    {wp.project.description && <p className="mt-1 text-sm text-slate-400">{wp.project.description}</p>}
                  </div>
                </div>
                <div className="flex items-center gap-2">
                  <span className={statusClass(wp.project.status)}>{statusLabel(wp.project.status)}</span>
                  <span className="badge-todo">{wp.open_prs} open PRs</span>
                </div>
              </div>

              {wp.branches.length === 0 ? (
                <div className="rounded-lg border border-dashed border-slate-800 p-6 text-center text-sm text-slate-500">
                  No repositories linked to this project yet.
                </div>
              ) : (
                <div className="space-y-4">
                  {wp.branches.map((repo) => <RepoBlock key={repo.repo_full_name} repo={repo} />)}
                </div>
              )}
            </section>
          ))
        )}
      </main>
    </>
  );
}

function RepoBlock({ repo }: { repo: WorkspaceProject['branches'][0] }) {
  return (
    <div className="rounded-lg border border-slate-800 bg-slate-900/40 p-4">
      <div className="mb-3 flex items-center justify-between">
        <a href={`https://github.com/${repo.repo_full_name}`} target="_blank" rel="noreferrer"
          className="inline-flex items-center gap-2 font-mono text-sm font-semibold hover:text-brand-300">
          <GitBranch className="h-4 w-4 text-brand-400" />
          {repo.repo_full_name}
          <ExternalLink className="h-3 w-3 opacity-50" />
        </a>
      </div>

      <div className="grid gap-4 md:grid-cols-3">
        <div>
          <h4 className="mb-1.5 text-[10px] font-semibold uppercase tracking-wider text-slate-500">Branches</h4>
          <ul className="space-y-1 text-xs">
            {repo.branches.slice(0, 5).map((b) => (
              <li key={b.name} className="flex items-center gap-1.5">
                <GitBranch className="h-3 w-3 text-slate-500" />
                <span className={b.is_default ? 'font-semibold text-brand-300' : ''}>{b.name}</span>
              </li>
            ))}
          </ul>
        </div>

        <div>
          <h4 className="mb-1.5 text-[10px] font-semibold uppercase tracking-wider text-slate-500">Recent commits</h4>
          <ul className="space-y-1 text-xs">
            {repo.recent_commits.slice(0, 5).map((c) => (
              <li key={c.sha} className="flex items-start gap-1.5">
                <GitCommit className="mt-0.5 h-3 w-3 text-slate-500" />
                <div className="min-w-0 flex-1">
                  <div className="truncate" title={c.message}>{c.message}</div>
                  <div className="text-[10px] text-slate-500">
                    <span className="font-mono">{c.sha}</span> · {c.author} · {timeAgo(c.at)}
                  </div>
                </div>
              </li>
            ))}
          </ul>
        </div>

        <div>
          <h4 className="mb-1.5 text-[10px] font-semibold uppercase tracking-wider text-slate-500">Open PRs</h4>
          {repo.open_prs.length === 0 ? (
            <p className="text-xs text-slate-500">No open PRs.</p>
          ) : (
            <ul className="space-y-1 text-xs">
              {repo.open_prs.slice(0, 5).map((pr) => (
                <li key={pr.number} className="flex items-start gap-1.5">
                  <GitPullRequest className="mt-0.5 h-3 w-3 text-emerald-400" />
                  <div className="min-w-0 flex-1">
                    <a href={pr.url} target="_blank" rel="noreferrer" className="truncate hover:text-brand-300" title={pr.title}>
                      #{pr.number} {pr.title}
                    </a>
                    <div className="text-[10px] text-slate-500">{pr.author} · {timeAgo(pr.opened_at)}</div>
                  </div>
                </li>
              ))}
            </ul>
          )}
        </div>
      </div>
    </div>
  );
}
