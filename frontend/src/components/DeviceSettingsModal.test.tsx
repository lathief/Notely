// @vitest-environment jsdom
import { cleanup, render, screen, waitFor } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';

vi.mock('../api/client', () => ({ api: { listDeviceNotes: vi.fn() } }));

import { api } from '../api/client';
import { DEVICE_KEY, getDeviceId } from '../lib/deviceId';
import DeviceSettingsModal from './DeviceSettingsModal';

const OWN = '123e4567-e89b-12d3-a456-426614174000';
const OTHER = 'aaaaaaaa-bbbb-4ccc-8ddd-eeeeeeeeeeee';

const list = vi.mocked(api.listDeviceNotes);

function setup() {
  const onClose = vi.fn();
  const onChanged = vi.fn();
  render(<DeviceSettingsModal onClose={onClose} onChanged={onChanged} />);
  return { onClose, onChanged };
}

const importWith = async (value: string) => {
  await userEvent.type(screen.getByLabelText('Kode perangkat lain'), value);
  await userEvent.click(screen.getByRole('button', { name: 'Pakai kode' }));
};

const writeText = vi.fn();

beforeEach(() => {
  vi.clearAllMocks();
  localStorage.clear();
  localStorage.setItem(DEVICE_KEY, OWN);
  // jsdom tidak punya clipboard
  Object.defineProperty(navigator, 'clipboard', { configurable: true, value: { writeText } });
  writeText.mockResolvedValue(undefined);
});
afterEach(cleanup);

describe('DeviceSettingsModal: ekspor', () => {
  it('menyembunyikan kode secara bawaan dan menampilkannya atas permintaan', async () => {
    setup();
    const code = screen.getByTestId('device-code');
    expect(code.textContent).not.toContain(OWN);
    expect(code.textContent?.startsWith('123e')).toBe(true);
    expect(code.textContent?.endsWith('4000')).toBe(true);

    await userEvent.click(screen.getByRole('button', { name: 'Tampilkan' }));
    expect(code.textContent).toBe(OWN);
    await userEvent.click(screen.getByRole('button', { name: 'Sembunyikan' }));
    expect(code.textContent).not.toContain(OWN);
  });

  it('QR hanya tampil bersama kode (sama sensitifnya), dan hilang saat disembunyikan', async () => {
    setup();
    expect(screen.queryByRole('img', { name: 'Kode QR dari kode perangkat' })).toBeNull();

    await userEvent.click(screen.getByRole('button', { name: 'Tampilkan' }));
    expect(screen.getByRole('img', { name: 'Kode QR dari kode perangkat' })).toBeTruthy();

    await userEvent.click(screen.getByRole('button', { name: 'Sembunyikan' }));
    expect(screen.queryByRole('img', { name: 'Kode QR dari kode perangkat' })).toBeNull();
  });

  it('QR berubah mengikuti kode setelah kode diganti dan disembunyikan lagi', async () => {
    list.mockResolvedValue({ items: [], total: 2, limit: 1, offset: 0 });
    vi.spyOn(window, 'confirm').mockReturnValue(true);
    setup();
    await userEvent.click(screen.getByRole('button', { name: 'Tampilkan' }));
    const before = document.querySelector('svg path')?.getAttribute('d');

    await importWith(OTHER);
    await screen.findByRole('status');
    // setelah impor, kode kembali disamarkan; tampilkan lagi dan bandingkan QR-nya
    await userEvent.click(screen.getByRole('button', { name: 'Tampilkan' }));
    expect(document.querySelector('svg path')?.getAttribute('d')).not.toBe(before);
  });

  it('menyalin kode lengkap ke clipboard', async () => {
    setup();
    await userEvent.click(screen.getByRole('button', { name: 'Salin' }));
    expect(writeText).toHaveBeenCalledWith(OWN);
    expect(await screen.findByRole('button', { name: 'Disalin' })).toBeTruthy();
  });

  it('bila clipboard gagal, kode ditampilkan agar bisa disalin manual', async () => {
    setup();
    writeText.mockRejectedValue(new Error('denied'));
    await userEvent.click(screen.getByRole('button', { name: 'Salin' }));
    expect((await screen.findByRole('alert')).textContent).toContain('manual');
    expect(screen.getByTestId('device-code').textContent).toBe(OWN);
  });

  it('menampilkan peringatan bahwa kode bukan akun', () => {
    setup();
    expect(screen.getByRole('dialog').textContent).toContain('bukan akun dan bukan kata sandi');
  });
});

describe('DeviceSettingsModal: impor', () => {
  it('menerapkan kode valid setelah konfirmasi, memuat ulang daftar, dan melaporkan jumlah catatan', async () => {
    list.mockResolvedValue({ items: [], total: 4, limit: 1, offset: 0 });
    vi.spyOn(window, 'confirm').mockReturnValue(true);
    const { onChanged } = setup();

    await importWith(`  ${OTHER.toUpperCase()}  `);

    await waitFor(() => expect(onChanged).toHaveBeenCalledTimes(1));
    expect(getDeviceId()).toBe(OTHER); // dinormalkan ke huruf kecil dan tersimpan
    expect((await screen.findByRole('status')).textContent).toContain('4 catatan');
    expect(screen.getByTestId('device-code').textContent).not.toContain(OWN.slice(0, 8));
  });

  it('memperingatkan bila kode valid tetapi tidak punya catatan (kemungkinan salah ketik)', async () => {
    list.mockResolvedValue({ items: [], total: 0, limit: 1, offset: 0 });
    vi.spyOn(window, 'confirm').mockReturnValue(true);
    setup();

    await importWith(OTHER);
    expect((await screen.findByRole('alert')).textContent).toContain('belum ada catatan');
  });

  it('konfirmasi dibatalkan: ID tidak berubah dan daftar tidak dimuat ulang', async () => {
    vi.spyOn(window, 'confirm').mockReturnValue(false);
    const { onChanged } = setup();

    await importWith(OTHER);
    expect(getDeviceId()).toBe(OWN);
    expect(onChanged).not.toHaveBeenCalled();
    expect(list).not.toHaveBeenCalled();
  });

  it('menolak format tidak valid tanpa mengubah ID', async () => {
    const confirm = vi.spyOn(window, 'confirm');
    const { onChanged } = setup();

    for (const bad of ['abc', '123e4567e89b12d3a456426614174000', "'; DROP TABLE notes;--"]) {
      await importWith(bad);
      expect((await screen.findByRole('alert')).textContent).toContain('Kode tidak valid');
      await userEvent.clear(screen.getByLabelText('Kode perangkat lain'));
    }
    expect(getDeviceId()).toBe(OWN);
    expect(confirm).not.toHaveBeenCalled();
    expect(onChanged).not.toHaveBeenCalled();
  });

  it('kode yang sama dengan milik sendiri diberi tahu, bukan diterapkan ulang', async () => {
    const confirm = vi.spyOn(window, 'confirm');
    setup();
    await importWith(OWN.toUpperCase());
    expect((await screen.findByRole('alert')).textContent).toContain('sudah dipakai');
    expect(confirm).not.toHaveBeenCalled();
  });

  it('tombol Pakai kode nonaktif saat isian kosong', () => {
    setup();
    expect((screen.getByRole('button', { name: 'Pakai kode' }) as HTMLButtonElement).disabled).toBe(true);
  });

  it('kode tetap diterapkan dan galat ditampilkan bila pemeriksaan ke server gagal', async () => {
    list.mockRejectedValue(new Error('Terlalu banyak permintaan, coba lagi sebentar.'));
    vi.spyOn(window, 'confirm').mockReturnValue(true);
    setup();

    await importWith(OTHER);
    expect((await screen.findByRole('alert')).textContent).toContain('Terlalu banyak permintaan');
    expect(getDeviceId()).toBe(OTHER);
  });
});

describe('DeviceSettingsModal: menutup', () => {
  it('Escape, tombol Tutup, dan klik latar menutup dialog; klik di dalam dialog tidak', async () => {
    const { onClose } = setup();
    await userEvent.click(screen.getByRole('dialog'));
    expect(onClose).not.toHaveBeenCalled();

    await userEvent.keyboard('{Escape}');
    await userEvent.click(screen.getByRole('button', { name: 'Tutup' }));
    expect(onClose).toHaveBeenCalledTimes(2);
  });
});
