'use client';

import { useState } from 'react';
import Link from 'next/link';
import { useRouter } from 'next/navigation';
import { ArrowRight, KeyRound } from 'lucide-react';
import { api } from '@/lib/api';
import { setStoredUser, setToken } from '@/lib/auth';
import { useUser } from '@/lib/user-context';

export default function SignInPage() {
  const router = useRouter();
  const { refresh } = useUser();
  const [accessKey, setAccessKey] = useState('');
  const [error, setError] = useState<string | null>(null);
  const [loading, setLoading] = useState(false);

  async function onSubmit(e: React.FormEvent) {
    e.preventDefault();
    setError(null); setLoading(true);
    try {
      const res = await api.post('/api/auth/key-exchange', { access_key: accessKey.trim() }, { auth: false });
      setToken(res.token);
      setStoredUser(res.user);
      await refresh();
      router.replace(res.user.role === 'admin' ? '/admin' : '/dashboard');
    } catch (err: any) { setError(err.message); }
    finally { setLoading(false); }
  }

  return (
    <main className="flex min-h-screen items-center justify-center bg-slate-950 px-4">
      <div className="w-full max-w-md animate-fade-in">
        <Link href="/" className="mb-6 flex items-center justify-center gap-2 font-display text-2xl font-bold">
          <KeyRound className="h-6 w-6 text-brand-400" />
          SynchroDev
        </Link>
        <form onSubmit={onSubmit} className="card space-y-4 p-7 shadow-glow">
          <div className="text-center">
            <h1 className="font-display text-2xl font-semibold">Enter your Access Key</h1>
            <p className="mt-1 text-sm text-slate-400">Issued by your team lead. Starts with <code className="rounded bg-slate-800 px-1 font-mono text-brand-300">sdk_</code>.</p>
          </div>
          {error && <div className="rounded-lg border border-red-500/40 bg-red-500/10 px-3 py-2 text-sm text-red-300">{error}</div>}
          <div>
            <label className="label">Access Key</label>
            <input
              required
              className="input-mono"
              value={accessKey}
              onChange={(e) => setAccessKey(e.target.value)}
              placeholder="sdk_abcdef..."
              autoComplete="off"
              autoFocus
            />
          </div>
          <button disabled={loading || !accessKey.trim()} className="btn-primary w-full">
            {loading ? 'Verifying...' : (<>Sign in <ArrowRight className="h-4 w-4" /></>)}
          </button>
          <p className="text-center text-xs text-slate-500">
            Lost your key? Ask your admin to issue a new one — the old one will be revoked.
          </p>
        </form>
      </div>
    </main>
  );
}
