'use client';

import { useEffect, useState } from 'react';
import { Copy, KeyRound, Plus, Trash2, UserCog } from 'lucide-react';
import Header from '@/components/Header';
import { api } from '@/lib/api';
import type { User } from '@/lib/types';
import { initials, timeAgo } from '@/lib/format';

export default function DevelopersPage() {
  const [devs, setDevs] = useState<User[]>([]);
  const [creating, setCreating] = useState(false);
  const [email, setEmail] = useState('');
  const [fullName, setFullName] = useState('');
  const [role, setRole] = useState<'developer' | 'admin'>('developer');
  const [error, setError] = useState<string | null>(null);
  const [issuedKey, setIssuedKey] = useState<{ user: User; key: string } | null>(null);

  async function load() {
    setDevs(await api.get<User[]>('/api/admin/developers') || []);
  }
  useEffect(() => { load().catch(() => {}); }, []);

  async function create(e: React.FormEvent) {
    e.preventDefault();
    setError(null);
    try {
      const res = await api.post<{ user: User; initial_access_key: string }>('/api/admin/developers', {
        email, full_name: fullName, role,
      });
      setIssuedKey({ user: res.user, key: res.initial_access_key });
      setEmail(''); setFullName('');
      setCreating(false);
      await load();
    } catch (err: any) { setError(err.message); }
  }

  async function deactivate(u: User) {
    if (!confirm(`Deactivate ${u.full_name}? All their Access Keys will be revoked.`)) return;
    await api.del(`/api/admin/developers/${u.id}`);
    await load();
  }

  return (
    <>
      <Header title="Developers" />
      <main className="flex-1 space-y-4 p-6">
        {issuedKey && (
          <div className="card border-brand-500/40 bg-brand-500/5 p-5 animate-pop">
            <div className="flex items-start gap-3">
              <KeyRound className="mt-1 h-5 w-5 text-brand-400" />
              <div className="flex-1">
                <h3 className="font-display font-semibold">Access Key issued — copy it now</h3>
                <p className="mt-1 text-sm text-slate-400">
                  This is the <strong>only</strong> time the plaintext is shown. Send it to <strong>{issuedKey.user.email}</strong> via a secure channel.
                </p>
                <div className="mt-3 flex items-center gap-2">
                  <code className="flex-1 rounded-lg bg-slate-900 px-3 py-2 font-mono text-sm">{issuedKey.key}</code>
                  <button onClick={() => { navigator.clipboard.writeText(issuedKey.key); }}
                    className="btn-secondary">
                    <Copy className="h-4 w-4" /> Copy
                  </button>
                </div>
                <button onClick={() => setIssuedKey(null)} className="btn-ghost mt-3 text-xs">Dismiss</button>
              </div>
            </div>
          </div>
        )}

        <div className="flex justify-end">
          <button onClick={() => setCreating(!creating)} className="btn-primary">
            <Plus className="h-4 w-4" /> New developer
          </button>
        </div>

        {creating && (
          <form onSubmit={create} className="card space-y-4 p-5">
            {error && <div className="rounded-lg border border-red-500/40 bg-red-500/10 px-3 py-2 text-sm text-red-300">{error}</div>}
            <div className="grid gap-3 md:grid-cols-3">
              <div>
                <label className="label">Full name</label>
                <input required className="input" value={fullName} onChange={(e) => setFullName(e.target.value)} placeholder="Jane Doe" />
              </div>
              <div>
                <label className="label">Email</label>
                <input type="email" required className="input" value={email} onChange={(e) => setEmail(e.target.value)} placeholder="jane@company.com" />
              </div>
              <div>
                <label className="label">Role</label>
                <select className="input" value={role} onChange={(e) => setRole(e.target.value as any)}>
                  <option value="developer">Developer</option>
                  <option value="admin">Admin</option>
                </select>
              </div>
            </div>
            <div className="flex justify-end gap-2 border-t border-slate-800 pt-3">
              <button type="button" onClick={() => setCreating(false)} className="btn-secondary">Cancel</button>
              <button type="submit" className="btn-primary">Create + issue Access Key</button>
            </div>
          </form>
        )}

        <div className="card overflow-hidden">
          <table className="w-full text-sm">
            <thead className="bg-slate-800/50 text-left text-[11px] uppercase tracking-wider text-slate-500">
              <tr>
                <th className="px-4 py-3">Developer</th>
                <th className="px-4 py-3">Role</th>
                <th className="px-4 py-3">Status</th>
                <th className="px-4 py-3">Joined</th>
                <th className="px-4 py-3">Last seen</th>
                <th className="px-4 py-3"></th>
              </tr>
            </thead>
            <tbody className="divide-y divide-slate-800">
              {devs.length === 0 ? (
                <tr><td colSpan={6} className="px-4 py-10 text-center text-sm text-slate-500">No developers yet.</td></tr>
              ) : devs.map((u) => (
                <tr key={u.id} className="hover:bg-slate-800/40">
                  <td className="px-4 py-3">
                    <div className="flex items-center gap-2.5">
                      <span className="flex h-8 w-8 items-center justify-center rounded-full text-xs font-semibold text-white" style={{ backgroundColor: u.color }}>
                        {initials(u.full_name)}
                      </span>
                      <div>
                        <div className="font-medium">{u.full_name}</div>
                        <div className="text-xs text-slate-500">{u.email}</div>
                      </div>
                    </div>
                  </td>
                  <td className="px-4 py-3">
                    <span className={u.role === 'admin' ? 'badge bg-brand-500/15 text-brand-300 ring-1 ring-brand-500/30' : 'badge-todo'}>
                      {u.role}
                    </span>
                  </td>
                  <td className="px-4 py-3">
                    <span className={u.is_active ? 'badge-done' : 'badge bg-red-500/15 text-red-300'}>
                      {u.is_active ? 'active' : 'deactivated'}
                    </span>
                  </td>
                  <td className="px-4 py-3 text-xs text-slate-500">{timeAgo(u.created_at)}</td>
                  <td className="px-4 py-3 text-xs text-slate-500">{timeAgo(u.last_seen_at)}</td>
                  <td className="px-4 py-3 text-right">
                    {u.is_active && (
                      <button onClick={() => deactivate(u)} className="btn-ghost text-xs text-red-400">
                        <Trash2 className="h-3.5 w-3.5" />
                      </button>
                    )}
                  </td>
                </tr>
              ))}
            </tbody>
          </table>
        </div>
      </main>
    </>
  );
}
