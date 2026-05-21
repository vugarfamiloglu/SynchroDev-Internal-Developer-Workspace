'use client';

const TOKEN_KEY = 'synchrodev_token';
const USER_KEY  = 'synchrodev_user';

export function getToken(): string | null {
  if (typeof window === 'undefined') return null;
  return localStorage.getItem(TOKEN_KEY);
}
export function setToken(t: string) { localStorage.setItem(TOKEN_KEY, t); }
export function clearAuth() {
  localStorage.removeItem(TOKEN_KEY);
  localStorage.removeItem(USER_KEY);
}
export function getStoredUser(): any | null {
  if (typeof window === 'undefined') return null;
  const v = localStorage.getItem(USER_KEY);
  return v ? JSON.parse(v) : null;
}
export function setStoredUser(u: any) { localStorage.setItem(USER_KEY, JSON.stringify(u)); }
