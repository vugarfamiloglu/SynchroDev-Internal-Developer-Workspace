'use client';

import { useEffect } from 'react';
import { useRouter } from 'next/navigation';
import Link from 'next/link';
import { ArrowRight, GitBranch, KanbanSquare, KeyRound, ShieldCheck, Timer, Users } from 'lucide-react';
import { getStoredUser, getToken } from '@/lib/auth';

export default function Landing() {
  const router = useRouter();

  useEffect(() => {
    if (getToken()) {
      const u = getStoredUser();
      router.replace(u?.role === 'admin' ? '/admin' : '/dashboard');
    }
  }, [router]);

  return (
    <main className="min-h-screen bg-slate-950 text-slate-100">
      <header className="container mx-auto flex items-center justify-between px-6 py-6">
        <Link href="/" className="flex items-center gap-2 font-display text-xl font-bold">
          <SyncLogo />
          <span>SynchroDev</span>
        </Link>
        <Link href="/sign-in" className="btn-primary">
          Sign in with Access Key <ArrowRight className="h-4 w-4" />
        </Link>
      </header>

      <section className="container mx-auto px-6 pt-16 pb-24 text-center">
        <div className="mx-auto mb-6 inline-flex items-center gap-2 rounded-full border border-brand-500/30 bg-brand-500/10 px-3 py-1 text-xs font-medium text-brand-300 animate-fade-in">
          <KeyRound className="h-3 w-3" /> Access-key only · no public sign-up
        </div>
        <h1 className="mx-auto max-w-3xl font-display text-5xl font-extrabold leading-tight md:text-6xl animate-fade-in">
          One place for{' '}
          <span className="bg-gradient-to-r from-brand-400 to-indigo-300 bg-clip-text text-transparent">
            everyone&apos;s work
          </span>
        </h1>
        <p className="mx-auto mt-6 max-w-2xl text-lg text-slate-300 animate-fade-in" style={{ animationDelay: '120ms' }}>
          Developers get a personal workspace integrated with their repos. The team lead gets a single pane of glass over the entire team — tasks, time, commits, and progress.
        </p>
      </section>

      <section className="container mx-auto grid gap-6 px-6 pb-24 md:grid-cols-3 stagger-fade">
        <Feature icon={<Users />} title="Two panels"
          desc="Admin commands; developer focuses. Both ship out of the box, with role-based access enforced server-side." />
        <Feature icon={<KanbanSquare />} title="Tasks + kanban"
          desc="Admin assigns; developer moves cards. Statuses: To Do · In Progress · Review · Done." />
        <Feature icon={<GitBranch />} title="GitHub-integrated"
          desc="Link company repos to projects. Branches, recent commits, open PRs — visible inside the developer's workspace." />
        <Feature icon={<Timer />} title="Time tracking"
          desc="Start/stop per task, or open-ended workday clock. Aggregates per project, per developer, per week." />
        <Feature icon={<ShieldCheck />} title="Access Keys"
          desc="Company-issued keys (bcrypt-hashed). Plaintext shown once on issue. Revoke instantly." />
        <Feature icon={<KeyRound />} title="Self-hosted"
          desc="One Go binary + one SQLite file. No third-party SaaS for your team's data." />
      </section>

      <footer className="border-t border-slate-800 py-8 text-center text-sm text-slate-500">
        SynchroDev · MIT license · Go + Next.js
      </footer>
    </main>
  );
}

function SyncLogo() {
  return (
    <svg width="28" height="28" viewBox="0 0 32 32" fill="none">
      <defs>
        <linearGradient id="sd-g" x1="0" y1="0" x2="32" y2="32" gradientUnits="userSpaceOnUse">
          <stop offset="0%" stopColor="#818cf8" />
          <stop offset="100%" stopColor="#4f46e5" />
        </linearGradient>
      </defs>
      <circle cx="16" cy="16" r="14" stroke="url(#sd-g)" strokeWidth="2" fill="none" />
      <path d="M10 16 a6 6 0 1 1 12 0" stroke="url(#sd-g)" strokeWidth="2.5" fill="none" strokeLinecap="round" />
      <circle cx="22" cy="16" r="2" fill="#818cf8" />
      <circle cx="10" cy="16" r="2" fill="#4f46e5" />
    </svg>
  );
}

function Feature({ icon, title, desc }: { icon: React.ReactNode; title: string; desc: string }) {
  return (
    <div className="card card-hover p-6">
      <div className="mb-3 inline-flex h-11 w-11 items-center justify-center rounded-xl bg-brand-500/15 text-brand-300 ring-1 ring-brand-500/30">
        {icon}
      </div>
      <h3 className="font-display text-lg font-semibold">{title}</h3>
      <p className="mt-2 text-sm text-slate-400">{desc}</p>
    </div>
  );
}
