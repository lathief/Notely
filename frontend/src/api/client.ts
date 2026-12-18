import { getDeviceId } from '../lib/deviceId';
import type { DeviceNotePage, TagCount } from '../types/device';
import type { Note } from '../types/note';

const API_BASE = '/api/v1';

export class ApiError extends Error {
  status: number;
  constructor(message: string, status: number) {
    super(message);
    this.status = status;
  }
}

// Dipakai bila server (atau proxy di depannya) membalas tanpa body JSON.
const STATUS_MESSAGE: Record<number, string> = {
  413: 'Judul atau isi catatan melebihi batas.',
  429: 'Terlalu banyak permintaan, coba lagi sebentar.',
};

async function request<T>(path: string, init?: RequestInit): Promise<T> {
  const res = await fetch(`${API_BASE}${path}`, {
    ...init,
    headers: { 'Content-Type': 'application/json', 'X-Device-ID': getDeviceId(), ...(init?.headers ?? {}) },
  });
  const text = await res.text();
  let body: { error?: string | { code?: string; message?: string } } = {};
  try {
    body = text ? JSON.parse(text) : {};
  } catch {
    /* body bukan JSON, pakai pesan bawaan di bawah */
  }
  if (!res.ok) {
    const errMsg = typeof body.error === 'string' ? body.error : body.error?.message;
    throw new ApiError(errMsg ?? STATUS_MESSAGE[res.status] ?? 'Terjadi kesalahan pada server', res.status);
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
  // Field yang tidak dikirim dibiarkan seperti semula di server; password "" atau ttl_hours 0 menghapus.
  listDeviceNotes: (params: { limit?: number; offset?: number; tag?: string; q?: string } = {}) => {
    const qs = new URLSearchParams();
    if (params.q) qs.set('q', params.q);
    if (params.limit) qs.set('limit', String(params.limit));
    if (params.offset) qs.set('offset', String(params.offset));
    if (params.tag) qs.set('tag', params.tag);
    const query = qs.toString();
    return request<DeviceNotePage>(`/devices/me/notes${query ? `?${query}` : ''}`);
  },
  listTags: () => request<{ tags: TagCount[] }>('/devices/me/tags'),
  /** Mengembalikan bentuk tag yang tersimpan di server (sudah dinormalkan). */
  addTag: (noteId: string, tag: string) =>
    request<{ tag: string }>(`/devices/me/notes/${encodeURIComponent(noteId)}/tags`, {
      method: 'POST',
      body: JSON.stringify({ tag }),
    }),
  removeTag: (noteId: string, tag: string) =>
    request<Record<string, never>>(
      `/devices/me/notes/${encodeURIComponent(noteId)}/tags/${encodeURIComponent(tag)}`,
      { method: 'DELETE' },
    ),
  /** Melepas catatan dari daftar perangkat ini. Catatannya sendiri tidak dihapus. */
  removeDeviceNote: (noteId: string) =>
    request<Record<string, never>>(`/devices/me/notes/${encodeURIComponent(noteId)}`, { method: 'DELETE' }),
  updateSettings: (editSlug: string, payload: { password?: string; ttl_hours?: number }) =>
    request<{ status: string }>(`/notes/${encodeURIComponent(editSlug)}/settings`, {
      method: 'PATCH',
      body: JSON.stringify(payload),
    }),
};
