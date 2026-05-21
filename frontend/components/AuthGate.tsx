'use client';

import { useEffect, useState } from 'react';
import { useRouter } from 'next/navigation';
import { getStoredUser, getToken } from '@/lib/auth';
import type { Role } from '@/lib/types';

interface Props {
  children: React.ReactNode;
  requireRole?: Role;
}

export default function AuthGate({ children, requireRole }: Props) {
  const router = useRouter();
  const [ready, setReady] = useState(false);

  useEffect(() => {
    if (!getToken()) { router.replace('/sign-in'); return; }
    const u = getStoredUser();
    if (requireRole && u?.role !== requireRole) {
      router.replace(u?.role === 'admin' ? '/admin' : '/dashboard');
      return;
    }
    setReady(true);
  }, [router, requireRole]);

  if (!ready) return <div className="flex h-screen items-center justify-center text-slate-500">Loading...</div>;
  return <>{children}</>;
}
