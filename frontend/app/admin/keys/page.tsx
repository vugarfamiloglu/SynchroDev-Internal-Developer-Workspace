'use client';

import { useEffect, useState } from 'react';
import { Copy, KeyRound, Plus, Trash2 } from 'lucide-react';
import Header from '@/components/Header';
import { api } from '@/lib/api';
import type { AccessKey, User } from '@/lib/types';
import { formatDate, timeAgo } from '@/lib/format';

export default function AccessKeysPage() {
  const [keys, setKeys] = useState<AccessKey[]>([]);
  const [users, setUsers] = useState<User[]>([]);
  const [creating, setCreating] = useState(false);
  const [userId, setUserId] = useState('');
  const [label, setLabel] = useState('');
  const [expires, setExpires] = useState('');
  const [issued, setIssued] = useState<{ user: string; key: string } | null>(null);
  const [error, setError] = useState<string | null>(null);

  async function load() {
    const [k, u] = await Promise.all([
      api.get<AccessKey[]>('/api/admin/keys'),
      api.get<User[]>('/api/admin/developers'),
    ]);
    setKeys(k || []);
    setUsers((u || []).filter(x => x.is_active));
  }
  useEffect(() => { load().catch(() => {}); }, []);

  async function create(e: React.FormEvent) {
    e.preventDefault();
    setError(null);
    try {
      const body: any = { label };
      if (expires) body.expires_at = new Date(expires).toISOString();
      const res = await api.post<{ user_id: string; access_key: string }>(
        `/api/admin/developers/${userId}/keys`, body);
      const u = users.find(x => x.id === userId);
      setIssued({ user: u?.email ?? '', key: res.access_key });
      setLabel(''); setExpires(''); setCreating(false);
      await load();
    } catch (err: any) { setError(err.message); }
  }

  async function revoke(k: AccessKey) {
    if (!confirm(`Revoke this Access Key? Whoever has it loses access immediately.`)) return;
    await api.del(`/api/admin/keys/${k.id}`);
    await load();
  }

  return (
    <>
      <Header title="Access Keys" />
      <main className="flex-1 space-y-4 p-6">
        {issued && (
          <div className="card border-brand-500/40 bg-brand-500/5 p-5 animate-pop">
            <div className="flex items-start gap-3">
              <KeyRound className="mt-1 h-5 w-5 text-brand-400" />
              <div className="flex-1">
                <h3 className="font-display font-semibold">New key for {issued.user}</h3>
                <p className="mt-1 text-sm text-slate-400">Plaintext is shown <strong>only this once</strong>.</p>
                <div className="mt-3 flex items-center gap-2">
                  <code className="flex-1 rounded-lg bg-slate-900 px-3 py-2 font-mono text-sm">{issued.key}</code>
                  <button onClick={() => navigator.clipboard.writeText(issued.key)} className="btn-secondary">
                    <Copy className="h-4 w-4" /> Copy
                  </button>
                </div>
                <button onClick={() => setIssued(null)} className="btn-ghost mt-3 text-xs">Dismiss</button>
              </div>
            </div>
          </div>
        )}

        <div className="flex justify-end">
          <button onClick={() => setCreating(!creating)} className="btn-primary">
            <Plus className="h-4 w-4" /> Issue new key
          </button>
        </div>

        {creating && (
          <form onSubmit={create} className="card space-y-4 p-5">
            {error && <div className="rounded-lg border border-red-500/40 bg-red-500/10 px-3 py-2 text-sm text-red-300">{error}</div>}
            <div className="grid gap-3 md:grid-cols-3">
              <div>
                <label className="label">For developer</label>
                <select required className="input" value={userId} onChange={(e) => setUserId(e.target.value)}>
                  <option value="">Select…</option>
                  {users.map((u) => <option key={u.id} value={u.id}>{u.full_name} ({u.email})</option>)}
                </select>
              </div>
              <div>
                <label className="label">Label</label>
                <input className="input" value={label} onChange={(e) => setLabel(e.target.value)} placeholder="laptop" />
              </div>
              <div>
                <label className="label">Expires (optional)</label>
                <input type="date" className="input" value={expires} onChange={(e) => setExpires(e.target.value)} />
              </div>
            </div>
            <div className="flex justify-end gap-2 border-t border-slate-800 pt-3">
              <button type="button" onClick={() => setCreating(false)} className="btn-secondary">Cancel</button>
              <button type="submit" className="btn-primary" disabled={!userId}>Issue key</button>
            </div>
          </form>
        )}

        <div className="card overflow-hidden">
          <table className="w-full text-sm">
            <thead className="bg-slate-800/50 text-left text-[11px] uppercase tracking-wider text-slate-500">
              <tr>
                <th className="px-4 py-3">Owner</th>
                <th className="px-4 py-3">Label</th>
                <th className="px-4 py-3">Prefix</th>
                <th className="px-4 py-3">Status</th>
                <th className="px-4 py-3">Expires</th>
                <th className="px-4 py-3">Last used</th>
                <th className="px-4 py-3"></th>
              </tr>
            </thead>
            <tbody className="divide-y divide-slate-800">
              {keys.length === 0 ? (
                <tr><td colSpan={7} className="px-4 py-10 text-center text-sm text-slate-500">No keys issued yet.</td></tr>
              ) : keys.map((k) => {
                const status = k.revoked_at ? 'revoked' :
                  (k.expires_at && new Date(k.expires_at) < new Date()) ? 'expired' : 'active';
                return (
                  <tr key={k.id} className="hover:bg-slate-800/40">
                    <td className="px-4 py-3">{k.user_email}</td>
                    <td className="px-4 py-3">{k.label || '—'}</td>
                    <td className="px-4 py-3 font-mono text-xs">{k.prefix}...</td>
                    <td className="px-4 py-3">
                      <span className={
                        status === 'active'  ? 'badge-done' :
                        status === 'expired' ? 'badge bg-amber-500/15 text-amber-300' :
                                               'badge bg-red-500/15 text-red-300'
                      }>{status}</span>
                    </td>
                    <td className="px-4 py-3 text-xs text-slate-500">{k.expires_at ? formatDate(k.expires_at) : 'never'}</td>
                    <td className="px-4 py-3 text-xs text-slate-500">{timeAgo(k.last_used_at)}</td>
                    <td className="px-4 py-3 text-right">
                      {!k.revoked_at && (
                        <button onClick={() => revoke(k)} className="btn-ghost text-xs text-red-400">
                          <Trash2 className="h-3.5 w-3.5" />
                        </button>
                      )}
                    </td>
                  </tr>
                );
              })}
            </tbody>
          </table>
        </div>
      </main>
    </>
  );
}
