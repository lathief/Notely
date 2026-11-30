import type { Note } from '../types/note';

const API_BASE = '/api/v1';

export class ApiError extends Error {
  status: number;
  constructor(message: string, status: number) {
    super(message);
    this.status = status;
  }
}

async function request<T>(path: string, init?: RequestInit): Promise<T> {
  const res = await fetch(`${API_BASE}${path}`, {
    ...init,
    headers: { 'Content-Type': 'application/json', ...(init?.headers ?? {}) },
  });
  const text = await res.text();
  const body = text ? JSON.parse(text) : {};
  if (!res.ok) {
    throw new ApiError(body.error ?? 'Terjadi kesalahan pada server', res.status);
  }
  return body as T;
}

export const api = {
  createNote: () => request<Note>('/notes', { method: 'POST' }),
  getNote: (slug: string) => request<Note>(`/notes/${encodeURIComponent(slug)}`),
  verifyPassword: (slug: string, password: string) =>
    request<{ note: Note; ws_token: string }>(`/notes/${encodeURIComponent(slug)}/verify`, {
      method: 'POST',
      body: JSON.stringify({ password }),
    }),
  updateSettings: (editSlug: string, payload: { password?: string; ttl_hours?: number }) =>
    request<{ status: string }>(`/notes/${encodeURIComponent(editSlug)}/settings`, {
      method: 'PATCH',
      body: JSON.stringify(payload),
    }),
};
