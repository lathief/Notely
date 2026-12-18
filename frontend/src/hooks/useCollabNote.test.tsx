// @vitest-environment jsdom
import { act, cleanup, renderHook } from '@testing-library/react';
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import { MAX_CONTENT_BYTES, MAX_TITLE_CHARS } from '../lib/limits';
import { useCollabNote } from './useCollabNote';

class FakeSocket {
  static instances: FakeSocket[] = [];
  static OPEN = 1;
  readyState = FakeSocket.OPEN;
  sent: string[] = [];
  onopen: (() => void) | null = null;
  onmessage: ((e: { data: string }) => void) | null = null;
  onerror: (() => void) | null = null;
  onclose: ((e: { code: number }) => void) | null = null;
  constructor(
    public url: string,
    public protocols?: string | string[],
  ) {
    FakeSocket.instances.push(this);
  }
  send(data: string) {
    this.sent.push(data);
  }
  close() {}
}

beforeEach(() => {
  FakeSocket.instances = [];
  vi.stubGlobal('WebSocket', FakeSocket);
  vi.useFakeTimers();
});
afterEach(() => {
  cleanup();
  vi.useRealTimers();
  vi.unstubAllGlobals();
});

const edit = (enabled = false) => renderHook(() => useCollabNote({ slug: 's', accessMode: 'EDIT', enabled }));

describe('useCollabNote: batas ukuran', () => {
  it('menerima perubahan di dalam batas', () => {
    const { result } = edit();
    act(() => result.current.updateContent('halo'));
    expect(result.current.content).toBe('halo');
    expect(result.current.limitError).toBeNull();
  });

  it('menolak isi di atas 1 MiB: state tidak berubah dan error tampil', () => {
    const { result } = edit();
    act(() => result.current.updateContent('halo'));
    act(() => result.current.updateContent('a'.repeat(MAX_CONTENT_BYTES + 1)));
    expect(result.current.content).toBe('halo');
    expect(result.current.limitError).toMatch(/1 MiB/);
  });

  it('menolak judul terlalu panjang, dan error hilang pada perubahan valid berikutnya', () => {
    const { result } = edit();
    act(() => result.current.updateTitle('x'.repeat(MAX_TITLE_CHARS + 1)));
    expect(result.current.title).toBe('');
    expect(result.current.limitError).toMatch(/255/);

    act(() => result.current.updateTitle('ok'));
    expect(result.current.title).toBe('ok');
    expect(result.current.limitError).toBeNull();
  });

  it('updateAll (impor file) juga dijaga', () => {
    const { result } = edit();
    act(() => result.current.updateAll('f.txt', 'a'.repeat(MAX_CONTENT_BYTES + 1)));
    expect(result.current.title).toBe('');
    expect(result.current.limitError).not.toBeNull();
  });
});

describe('useCollabNote: koneksi', () => {
  it('mengirim CONTENT_UPDATE setelah debounce 300 ms', () => {
    const { result } = edit(true);
    const socket = FakeSocket.instances[0];
    act(() => result.current.updateContent('halo'));
    expect(socket.sent).toHaveLength(0);
    act(() => void vi.advanceTimersByTime(300));
    expect(socket.sent).toHaveLength(1);
    expect(JSON.parse(socket.sent[0])).toMatchObject({ type: 'CONTENT_UPDATE', payload: { content: 'halo' } });
  });

  it('menampilkan pesan saat server menutup koneksi dengan kode 1009', () => {
    const { result } = edit(true);
    act(() => FakeSocket.instances[0].onclose?.({ code: 1009 }));
    expect(result.current.limitError).toMatch(/batas ukuran/);
    expect(result.current.connected).toBe(false);
  });

  it('kode penutupan lain tidak menampilkan pesan batas', () => {
    const { result } = edit(true);
    act(() => FakeSocket.instances[0].onclose?.({ code: 1006 }));
    expect(result.current.limitError).toBeNull();
  });

  it('mengantrekan ketikan saat koneksi putus dan menyinkronkannya setelah reconnect INIT_STATE', () => {
    const { result } = edit(true);
    const first = FakeSocket.instances[0];
    act(() => {
      first.readyState = 3; // CLOSED
      first.onclose?.({ code: 1006 });
    });

    // Pengguna mengetik saat socket sedang putus / menunggu reconnect.
    act(() => result.current.updateContent('ketikan saat offline'));
    expect(result.current.content).toBe('ketikan saat offline');
    expect(result.current.syncStatus).toBe('OFFLINE');

    // Jeda reconnect 1 detik lewat -> socket baru terbuka.
    act(() => void vi.advanceTimersByTime(1000));
    expect(FakeSocket.instances).toHaveLength(2);
    const second = FakeSocket.instances[1];
    act(() => {
      second.readyState = FakeSocket.OPEN;
      second.onopen?.();
      second.onmessage?.({
        data: JSON.stringify({
          type: 'INIT_STATE',
          payload: { title: 'Lama', content: 'isi lama di server', active_users: 1 },
        }),
      });
    });

    // Ketikan lokal tidak boleh tertimpa dan langsung dikirim ke server.
    expect(result.current.content).toBe('ketikan saat offline');
    expect(second.sent).toHaveLength(1);
    expect(JSON.parse(second.sent[0])).toMatchObject({
      type: 'CONTENT_UPDATE',
      payload: { content: 'ketikan saat offline' },
    });
  });

  it('mengirim ws_token lewat Sec-WebSocket-Protocol tanpa query string di URL', () => {
    renderHook(() => useCollabNote({ slug: 'rahasia-slug', accessMode: 'EDIT', enabled: true, token: 'tok123.sig' }));
    const socket = FakeSocket.instances[0];
    expect(socket.url).not.toContain('token=');
    expect(socket.protocols).toEqual(['notely', 'notely-token.tok123.sig']);
  });
});
