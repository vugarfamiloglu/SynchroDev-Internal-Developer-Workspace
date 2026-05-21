'use client';

import { useRouter } from 'next/navigation';
import { LogOut } from 'lucide-react';
import { useUser } from '@/lib/user-context';
import { clearAuth } from '@/lib/auth';
import { initials } from '@/lib/format';

export default function Header({ title, children }: { title: string; children?: React.ReactNode }) {
  const router = useRouter();
  const { user } = useUser();

  function logout() {
    if (!confirm('Sign out?')) return;
    clearAuth();
    router.replace('/sign-in');
  }

  return (
    <header className="flex items-center justify-between border-b border-slate-800 bg-slate-900/80 px-6 py-4">
      <div className="flex items-center gap-3">
        <h1 className="font-display text-xl font-semibold">{title}</h1>
        {children}
      </div>
      <div className="flex items-center gap-3">
        {user && (
          <div className="flex items-center gap-2 text-sm">
            <span className="flex h-8 w-8 items-center justify-center rounded-full font-semibold text-white"
              style={{ backgroundColor: user.color }}>
              {initials(user.full_name || user.email)}
            </span>
            <div className="hidden md:block">
              <div className="font-medium">{user.full_name}</div>
              <div className="text-[10px] uppercase text-slate-500">{user.role}</div>
            </div>
          </div>
        )}
        <button onClick={logout} className="btn-secondary" title="Sign out">
          <LogOut className="h-4 w-4" />
        </button>
      </div>
    </header>
  );
}
