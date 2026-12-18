import { afterEach, describe, expect, it, vi } from 'vitest';
import { api, ApiError } from './client';

function stubFetch(body: string, status: number) {
  vi.stubGlobal('fetch', vi.fn(async () => new Response(body, { status })));
}

afterEach(() => vi.unstubAllGlobals());

describe('api error handling', () => {
  it('memakai pesan error dari body JSON terstruktur maupun format lama', async () => {
    stubFetch('{"error":{"code":"NOTE_NOT_FOUND","message":"Catatan tidak ditemukan"}}', 404);
    await expect(api.getNote('x')).rejects.toMatchObject({ message: 'Catatan tidak ditemukan', status: 404 });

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

  it('menyertakan header X-Device-ID berformat UUID pada setiap permintaan', async () => {
    const fetchMock = vi.fn(async () => new Response('{}', { status: 200 }));
    vi.stubGlobal('fetch', fetchMock);
    await api.getNote('x');
    const headers = (fetchMock.mock.calls[0] as unknown as [string, RequestInit])[1].headers as Record<string, string>;
    expect(headers['X-Device-ID']).toMatch(/^[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}$/);
  });

  it('listDeviceNotes menyusun query hanya untuk parameter yang diisi', async () => {
    const fetchMock = vi.fn(async () => new Response('{"items":[],"total":0,"limit":20,"offset":0}', { status: 200 }));
    vi.stubGlobal('fetch', fetchMock);
    await api.listDeviceNotes();
    await api.listDeviceNotes({ limit: 20, offset: 40 });
    const urls = fetchMock.mock.calls.map((c) => (c as unknown as [string])[0]);
    expect(urls).toEqual(['/api/v1/devices/me/notes', '/api/v1/devices/me/notes?limit=20&offset=40']);
  });

  it('listDeviceNotes menyertakan tag, addTag/removeTag/listTags memakai endpoint yang benar', async () => {
    const fetchMock = vi.fn(async () => new Response('{}', { status: 200 }));
    vi.stubGlobal('fetch', fetchMock);
    await api.listDeviceNotes({ tag: 'kerja' });
    await api.addTag('n 1', 'Kerja');
    await api.removeTag('n1', 'a b');
    await api.listTags();
    const calls = fetchMock.mock.calls.map((c) => c as unknown as [string, RequestInit]);
    expect(calls.map(([u]) => u)).toEqual([
      '/api/v1/devices/me/notes?tag=kerja',
      '/api/v1/devices/me/notes/n%201/tags',
      '/api/v1/devices/me/notes/n1/tags/a%20b',
      '/api/v1/devices/me/tags',
    ]);
    expect(calls[1][1].method).toBe('POST');
    expect(calls[1][1].body).toBe('{"tag":"Kerja"}');
    expect(calls[2][1].method).toBe('DELETE');
  });

  it('listDeviceNotes meng-encode kata kunci pencarian', async () => {
    const fetchMock = vi.fn(async () => new Response('{}', { status: 200 }));
    vi.stubGlobal('fetch', fetchMock);
    await api.listDeviceNotes({ q: 'rapat & "tim"', tag: 'kerja' });
    const url = (fetchMock.mock.calls[0] as unknown as [string])[0];
    expect(new URL(url, 'http://x').searchParams.get('q')).toBe('rapat & "tim"');
    expect(new URL(url, 'http://x').searchParams.get('tag')).toBe('kerja');
  });

  it('removeDeviceNote memakai DELETE dan menerima 204 tanpa body', async () => {
    const fetchMock = vi.fn(async () => new Response(null, { status: 204 }));
    vi.stubGlobal('fetch', fetchMock);
    await expect(api.removeDeviceNote('a/b')).resolves.toEqual({});
    const [url, init] = fetchMock.mock.calls[0] as unknown as [string, RequestInit];
    expect(url).toBe('/api/v1/devices/me/notes/a%2Fb');
    expect(init.method).toBe('DELETE');
  });

  it('mengembalikan body JSON bila sukses', async () => {
    stubFetch('{"status":"SETTINGS_UPDATED"}', 200);
    await expect(api.updateSettings('e', { ttl_hours: 0 })).resolves.toEqual({ status: 'SETTINGS_UPDATED' });
  });
});
