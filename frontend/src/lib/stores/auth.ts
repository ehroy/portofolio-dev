import { writable } from 'svelte/store';
import { browser } from '$app/environment';

interface User {
  id: number;
  username: string;
  role: string;
}

interface AuthState {
  user: User | null;
  token: string | null;
  isAuthenticated: boolean;
}

const initialState: AuthState = {
  user: null,
  token: browser ? localStorage.getItem('token') : null,
  isAuthenticated: false
};

export const auth = writable<AuthState>(initialState);

export async function login(username: string, password: string) {
  const res = await fetch('/api/auth/login', {
    method: 'POST',
    headers: { 'Content-Type': 'application/json' },
    body: JSON.stringify({ username, password })
  });

  if (!res.ok) {
    const err = await res.json().catch(() => ({ error: 'Login request failed (server returned invalid response)' }));
    throw new Error(err.error || 'Login failed');
  }

  const data = await res.json().catch(() => {
    throw new Error('Invalid JSON response from server');
  });
  if (browser) localStorage.setItem('token', data.token);

  auth.set({
    user: data.user,
    token: data.token,
    isAuthenticated: true
  });

  return data;
}

export async function logout() {
  if (browser) localStorage.removeItem('token');
  auth.set({ user: null, token: null, isAuthenticated: false });
}

export async function checkAuth() {
  const token = browser ? localStorage.getItem('token') : null;
  if (!token) return false;

  try {
    const res = await fetch('/api/auth/me', {
      headers: { Authorization: `Bearer ${token}` }
    });

    if (!res.ok) {
      logout();
      return false;
    }

    const data = await res.json();
    auth.set({ user: data, token, isAuthenticated: true });
    return true;
  } catch {
    logout();
    return false;
  }
}
