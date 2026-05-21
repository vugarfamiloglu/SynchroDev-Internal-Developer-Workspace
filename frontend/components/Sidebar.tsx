'use client';

import Link from 'next/link';
import { usePathname } from 'next/navigation';
import { Activity, FolderKanban, GitBranch, Key, KanbanSquare, LayoutDashboard, ListChecks, Timer, Users } from 'lucide-react';
import clsx from 'clsx';

interface Item { href: string; label: string; icon: React.ComponentType<{ className?: string }>; }

const adminItems: Item[] = [
  { href: '/admin',             label: 'Overview',     icon: LayoutDashboard },
  { href: '/admin/developers',  label: 'Developers',   icon: Users },
  { href: '/admin/keys',        label: 'Access Keys',  icon: Key },
  { href: '/admin/projects',    label: 'Projects',     icon: FolderKanban },
  { href: '/admin/tasks',       label: 'Tasks',        icon: ListChecks },
  { href: '/admin/monitoring',  label: 'Monitoring',   icon: Activity },
];

const devItems: Item[] = [
  { href: '/dashboard',           label: 'Dashboard',    icon: LayoutDashboard },
  { href: '/dashboard/workspace', label: 'Workspace',    icon: GitBranch },
  { href: '/dashboard/tasks',     label: 'Tasks',        icon: KanbanSquare },
  { href: '/dashboard/time',      label: 'Time tracking', icon: Timer },
];

export default function Sidebar({ panel }: { panel: 'admin' | 'developer' }) {
  const pathname = usePathname();
  const items = panel === 'admin' ? adminItems : devItems;
  return (
    <aside className="hidden w-60 shrink-0 flex-col border-r border-slate-800 bg-slate-900/80 px-3 py-5 md:flex">
      <Link href={panel === 'admin' ? '/admin' : '/dashboard'} className="mb-6 flex items-center gap-2 px-2 font-display text-lg font-bold">
        <SyncLogo />
        <span>SynchroDev</span>
      </Link>
      <div className="mb-3 px-3 text-[10px] font-semibold uppercase tracking-wider text-slate-500">
        {panel === 'admin' ? 'Admin Console' : 'Developer Workspace'}
      </div>
      <nav className="flex-1 space-y-1">
        {items.map((it) => {
          const active = pathname === it.href || (it.href !== '/admin' && it.href !== '/dashboard' && pathname?.startsWith(it.href));
          // For root items, only exact match counts.
          const Icon = it.icon;
          return (
            <Link key={it.href} href={it.href}
              className={clsx(
                'flex items-center gap-3 rounded-lg px-3 py-2 text-sm font-medium transition-colors',
                active
                  ? 'bg-brand-500/15 text-brand-300'
                  : 'text-slate-400 hover:bg-slate-800/60 hover:text-slate-100'
              )}>
              <Icon className="h-4 w-4" /> {it.label}
            </Link>
          );
        })}
      </nav>
      <div className="rounded-lg bg-slate-800/50 px-3 py-2 text-[11px] text-slate-500">
        SynchroDev v1.0
      </div>
    </aside>
  );
}

function SyncLogo() {
  return (
    <svg width="22" height="22" viewBox="0 0 32 32" fill="none">
      <defs>
        <linearGradient id="sd-g2" x1="0" y1="0" x2="32" y2="32" gradientUnits="userSpaceOnUse">
          <stop offset="0%" stopColor="#818cf8" />
          <stop offset="100%" stopColor="#4f46e5" />
        </linearGradient>
      </defs>
      <circle cx="16" cy="16" r="14" stroke="url(#sd-g2)" strokeWidth="2" fill="none" />
      <path d="M10 16 a6 6 0 1 1 12 0" stroke="url(#sd-g2)" strokeWidth="2.5" fill="none" strokeLinecap="round" />
      <circle cx="22" cy="16" r="2" fill="#818cf8" />
      <circle cx="10" cy="16" r="2" fill="#4f46e5" />
    </svg>
  );
}
