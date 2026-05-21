import { format, formatDistanceToNow } from 'date-fns';

export function timeAgo(d: string | Date | undefined | null): string {
  if (!d) return '—';
  try { return formatDistanceToNow(new Date(d), { addSuffix: true }); } catch { return '—'; }
}

export function formatDate(d: string | Date | undefined | null, fmt = 'MMM d, yyyy'): string {
  if (!d) return '—';
  try { return format(new Date(d), fmt); } catch { return '—'; }
}

export function formatDuration(seconds: number): string {
  if (!seconds || seconds < 0) return '0m';
  const h = Math.floor(seconds / 3600);
  const m = Math.floor((seconds % 3600) / 60);
  const s = seconds % 60;
  if (h > 0) return `${h}h ${m}m`;
  if (m > 0) return `${m}m`;
  return `${s}s`;
}

export function statusClass(s: string): string {
  return {
    todo: 'badge-todo',
    in_progress: 'badge-in_progress',
    review: 'badge-review',
    done: 'badge-done',
    planning: 'badge-todo',
    on_hold: 'badge-review',
    completed: 'badge-done',
  }[s] ?? 'badge-todo';
}

export function priorityClass(p: string): string {
  return {
    low: 'badge-low',
    medium: 'badge-medium',
    high: 'badge-high',
    urgent: 'badge-urgent',
  }[p] ?? 'badge-low';
}

export function statusLabel(s: string): string {
  return s.replace(/_/g, ' ').toUpperCase();
}

export function initials(name: string): string {
  return name.split(/\s+/).filter(Boolean).slice(0, 2).map(w => w[0]?.toUpperCase()).join('') || '?';
}
