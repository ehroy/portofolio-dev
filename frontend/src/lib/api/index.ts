import { browser } from '$app/environment';

function getToken(): string | null {
  return browser ? localStorage.getItem('token') : null;
}

function authHeaders(): HeadersInit {
  const token = getToken();
  return token ? { Authorization: `Bearer ${token}`, 'Content-Type': 'application/json' } : { 'Content-Type': 'application/json' };
}

async function request(url: string, options: RequestInit = {}) {
  const res = await fetch(url, {
    ...options,
    headers: { ...authHeaders(), ...options.headers }
  });

  if (!res.ok) {
    const err = await res.json().catch(() => ({ error: 'Request failed' }));
    throw new Error(err.error || `HTTP ${res.status}`);
  }

  return res.json();
}

// Profile API
export const profileApi = {
  get: () => fetch('/api/profile').then(r => r.json()),
  update: (data: unknown) => request('/api/admin/profile', { method: 'PUT', body: JSON.stringify(data) }),
  uploadAvatar: (file: File) => {
    const form = new FormData();
    form.append('avatar', file);
    return fetch('/api/admin/profile/avatar', {
      method: 'POST',
      headers: { Authorization: `Bearer ${getToken()}` },
      body: form
    }).then(r => r.json());
  },
  uploadCV: (file: File) => {
    const form = new FormData();
    form.append('cv', file);
    return fetch('/api/admin/profile/cv', {
      method: 'POST',
      headers: { Authorization: `Bearer ${getToken()}` },
      body: form
    }).then(r => r.json());
  }
};

// Portfolio API
export const portfolioApi = {
  list: (params?: { featured?: boolean; category?: string }) => {
    const q = new URLSearchParams();
    if (params?.featured) q.set('featured', 'true');
    if (params?.category) q.set('category', params.category);
    return fetch(`/api/portfolios?${q}`).then(r => r.json());
  },
  get: (id: number) => fetch(`/api/portfolios/${id}`).then(r => r.json()),
  create: (data: unknown) => request('/api/admin/portfolios', { method: 'POST', body: JSON.stringify(data) }),
  update: (id: number, data: unknown) => request(`/api/admin/portfolios/${id}`, { method: 'PUT', body: JSON.stringify(data) }),
  delete: (id: number) => request(`/api/admin/portfolios/${id}`, { method: 'DELETE' }),
  uploadImage: (id: number, file: File) => {
    const form = new FormData();
    form.append('image', file);
    return fetch(`/api/admin/portfolios/${id}/image`, {
      method: 'POST',
      headers: { Authorization: `Bearer ${getToken()}` },
      body: form
    }).then(r => r.json());
  }
};

// Articles API
export const articleApi = {
  list: (params?: { tag?: string }) => {
    const q = new URLSearchParams();
    if (params?.tag) q.set('tag', params.tag);
    return fetch(`/api/articles?${q}`).then(r => r.json());
  },
  get: (slug: string) => fetch(`/api/articles/${slug}`).then(r => r.json()),
  create: (data: unknown) => request('/api/admin/articles', { method: 'POST', body: JSON.stringify(data) }),
  update: (id: number, data: unknown) => request(`/api/admin/articles/${id}`, { method: 'PUT', body: JSON.stringify(data) }),
  delete: (id: number) => request(`/api/admin/articles/${id}`, { method: 'DELETE' }),
  adminList: () => request('/api/articles', { headers: authHeaders() })
};

// Stats
export const statsApi = {
  get: () => request('/api/admin/stats')
};
