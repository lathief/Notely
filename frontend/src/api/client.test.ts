import { afterEach, describe, expect, it, vi } from 'vitest';
import { api, ApiError } from './client';

function stubFetch(body: string, status: number) {
  vi.stubGlobal('fetch', vi.fn(async () => new Response(body, { status })));
}

afterEach(() => vi.unstubAllGlobals());

describe('api error handling', () => {
  it('memakai pesan error dari body JSON', async () => {
    stubFetch('{"error":"Catatan tidak ditemukan"}', 404);
    await expect(api.getNote('x')).rejects.toMatchObject({ message: 'Catatan tidak ditemukan', status: 404 });
  });

  it('429 tanpa body JSON (teks dari proxy) tetap menjadi ApiError berpesan jelas', async () => {
    stubFetch('Too Many Requests', 429);
    const err = await api.createNote().catch((e: unknown) => e);
    expect(err).toBeInstanceOf(ApiError);
    expect(err).toMatchObject({ status: 429, message: expect.stringContaining('Terlalu banyak') });
  });

  it('413 tanpa body JSON berpesan batas ukuran', async () => {
    stubFetch('Request Entity Too Large', 413);
    await expect(api.getNote('x')).rejects.toMatchObject({ status: 413, message: expect.stringContaining('melebihi batas') });
  });

  it('status lain tanpa body memakai pesan umum', async () => {
    stubFetch('', 502);
    await expect(api.getNote('x')).rejects.toMatchObject({ status: 502, message: 'Terjadi kesalahan pada server' });
  });

  it('mengembalikan body JSON bila sukses', async () => {
    stubFetch('{"status":"SETTINGS_UPDATED"}', 200);
    await expect(api.updateSettings('e', { ttl_hours: 0 })).resolves.toEqual({ status: 'SETTINGS_UPDATED' });
  });
});
