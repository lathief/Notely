// @vitest-environment jsdom
import { beforeEach, describe, expect, it, vi } from 'vitest';

const UUID = /^[0-9a-f]{8}-[0-9a-f]{4}-4[0-9a-f]{3}-[89ab][0-9a-f]{3}-[0-9a-f]{12}$/;

// memoryId bersifat tingkat modul, jadi muat modul baru di setiap test
async function load() {
  vi.resetModules();
  return import('./deviceId');
}

beforeEach(() => {
  localStorage.clear();
  vi.restoreAllMocks();
  vi.unstubAllGlobals();
});

describe('getDeviceId', () => {
  it('membuat UUID v4 dan menyimpannya, lalu mengembalikan nilai yang sama', async () => {
    const { getDeviceId, DEVICE_KEY } = await load();
    const id = getDeviceId();
    expect(id).toMatch(UUID);
    expect(localStorage.getItem(DEVICE_KEY)).toBe(id);
    expect(getDeviceId()).toBe(id);
  });

  it('memakai ID tersimpan (dinormalkan) dan mengganti nilai yang rusak', async () => {
    const { getDeviceId, DEVICE_KEY } = await load();
    localStorage.setItem(DEVICE_KEY, '123E4567-E89B-12D3-A456-426614174000');
    expect(getDeviceId()).toBe('123e4567-e89b-12d3-a456-426614174000');

    localStorage.setItem(DEVICE_KEY, 'rusak');
    expect(getDeviceId()).toMatch(UUID);
  });

  it('tanpa crypto.randomUUID (konteks tidak aman) tetap menghasilkan UUID v4', async () => {
    const { getDeviceId } = await load();
    const real = globalThis.crypto;
    vi.stubGlobal('crypto', { getRandomValues: real.getRandomValues.bind(real) });
    expect(getDeviceId()).toMatch(UUID);
  });

  it('bila localStorage diblokir, ID stabil selama sesi', async () => {
    const { getDeviceId } = await load();
    vi.spyOn(Storage.prototype, 'getItem').mockImplementation(() => {
      throw new Error('blocked');
    });
    vi.spyOn(Storage.prototype, 'setItem').mockImplementation(() => {
      throw new Error('blocked');
    });
    const id = getDeviceId();
    expect(id).toMatch(UUID);
    expect(getDeviceId()).toBe(id);
  });
});

describe('setDeviceId', () => {
  it('menerima UUID valid dan menyimpannya dalam huruf kecil', async () => {
    const { setDeviceId, getDeviceId } = await load();
    expect(setDeviceId('  123E4567-E89B-12D3-A456-426614174000 ')).toBe(true);
    expect(getDeviceId()).toBe('123e4567-e89b-12d3-a456-426614174000');
  });

  it('menolak format tidak valid tanpa mengubah ID', async () => {
    const { setDeviceId, getDeviceId } = await load();
    const before = getDeviceId();
    for (const bad of ['', 'abc', '123e4567e89b12d3a456426614174000', '<script>']) {
      expect(setDeviceId(bad)).toBe(false);
    }
    expect(getDeviceId()).toBe(before);
  });
});
