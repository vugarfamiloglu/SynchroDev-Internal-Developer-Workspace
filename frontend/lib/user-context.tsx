'use client';

import { createContext, useCallback, useContext, useEffect, useState } from 'react';
import { api } from './api';
import { getStoredUser, getToken, setStoredUser } from './auth';
import type { User } from './types';

interface Ctx {
  user: User | null;
  loading: boolean;
  refresh: () => Promise<void>;
}

const UserContext = createContext<Ctx>({ user: null, loading: true, refresh: async () => {} });

export function UserProvider({ children }: { children: React.ReactNode }) {
  const [user, setUser] = useState<User | null>(null);
  const [loading, setLoading] = useState(true);

  const refresh = useCallback(async () => {
    if (!getToken()) { setUser(null); setLoading(false); return; }
    try {
      const me = await api.get<User>('/api/me');
      setUser(me);
      setStoredUser(me);
    } catch { /* AuthGate redirects on 401 */ }
    finally { setLoading(false); }
  }, []);

  useEffect(() => {
    const cached = getStoredUser();
    if (cached) { setUser(cached); setLoading(false); }
    refresh();
  }, [refresh]);

  return <UserContext.Provider value={{ user, loading, refresh }}>{children}</UserContext.Provider>;
}

export function useUser() { return useContext(UserContext); }
