// @vitest-environment jsdom
import { cleanup, render, screen, waitFor } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { MemoryRouter } from 'react-router-dom';
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import type { DeviceNoteItem, DeviceNotePage } from '../types/device';

vi.mock('../api/client', () => ({
  api: { listDeviceNotes: vi.fn(), removeDeviceNote: vi.fn() },
  ApiError: class extends Error {},
}));

import { api } from '../api/client';
import HomePage from './HomePage';

const list = vi.mocked(api.listDeviceNotes);
const removeNote = vi.mocked(api.removeDeviceNote);

const item = (over: Partial<DeviceNoteItem> = {}): DeviceNoteItem => ({
  note_id: 'n1',
  slug: 'EDITSLUG',
  role: 'EDIT',
  title: 'Rapat mingguan',
  is_protected: false,
  expires_at: null,
  last_edited_at: new Date().toISOString(),
  last_opened_at: new Date().toISOString(),
  ...over,
});

const page = (items: DeviceNoteItem[], total = items.length): DeviceNotePage => ({ items, total, limit: 20, offset: 0 });

const renderHome = () =>
  render(
    <MemoryRouter>
      <HomePage />
    </MemoryRouter>,
  );

beforeEach(() => vi.clearAllMocks());
afterEach(cleanup);

describe('HomePage', () => {
  it('menampilkan catatan dengan tautan sesuai role', async () => {
    list.mockResolvedValue(page([item(), item({ note_id: 'n2', slug: 'VIEWSLUG', role: 'VIEW', title: 'Dokumen' })]));
    renderHome();

    const edit = await screen.findByRole('link', { name: /Rapat mingguan/ });
    expect(edit.getAttribute('href')).toBe('/e/EDITSLUG');
    expect(screen.getByRole('link', { name: /Dokumen/ }).getAttribute('href')).toBe('/v/VIEWSLUG');
    expect(screen.getByText('Edit')).toBeTruthy();
    expect(screen.getByText('Baca')).toBeTruthy();
  });

  it('menandai catatan berpassword', async () => {
    list.mockResolvedValue(page([item({ is_protected: true })]));
    renderHome();
    expect(await screen.findByText('Terkunci')).toBeTruthy();
  });

  it('menampilkan keadaan kosong dengan tombol buat catatan', async () => {
    list.mockResolvedValue(page([]));
    renderHome();
    const link = await screen.findByRole('link', { name: 'Buat catatan pertama' });
    expect(link.getAttribute('href')).toBe('/new');
  });

  it('menampilkan pesan error bila daftar gagal dimuat', async () => {
    list.mockRejectedValue(new Error('Terlalu banyak permintaan, coba lagi sebentar.'));
    renderHome();
    expect((await screen.findByRole('alert')).textContent).toContain('Terlalu banyak permintaan');
  });

  it('memuat halaman berikutnya tanpa menduplikasi baris', async () => {
    list.mockResolvedValueOnce(page([item()], 2));
    list.mockResolvedValueOnce(page([item(), item({ note_id: 'n2', title: 'Kedua', slug: 'S2' })], 2));
    renderHome();

    await userEvent.click(await screen.findByRole('button', { name: /Muat lebih banyak \(1 lagi\)/ }));
    expect(await screen.findByText('Kedua')).toBeTruthy();
    expect(screen.getAllByText('Rapat mingguan')).toHaveLength(1);
    expect(list).toHaveBeenLastCalledWith({ limit: 20, offset: 1 });
    expect(screen.queryByRole('button', { name: /Muat lebih banyak/ })).toBeNull();
  });

  it('melepas catatan dari daftar setelah konfirmasi', async () => {
    list.mockResolvedValue(page([item()]));
    removeNote.mockResolvedValue({});
    vi.spyOn(window, 'confirm').mockReturnValue(true);
    renderHome();

    await userEvent.click(await screen.findByRole('button', { name: /Hapus Rapat mingguan dari daftar/ }));
    await waitFor(() => expect(screen.queryByText('Rapat mingguan')).toBeNull());
    expect(removeNote).toHaveBeenCalledWith('n1');
  });

  it('tidak melepas bila konfirmasi dibatalkan', async () => {
    list.mockResolvedValue(page([item()]));
    vi.spyOn(window, 'confirm').mockReturnValue(false);
    renderHome();

    await userEvent.click(await screen.findByRole('button', { name: /Hapus Rapat mingguan dari daftar/ }));
    expect(removeNote).not.toHaveBeenCalled();
    expect(screen.getByText('Rapat mingguan')).toBeTruthy();
  });

  it('menampilkan error dan mempertahankan baris bila pelepasan gagal', async () => {
    list.mockResolvedValue(page([item()]));
    removeNote.mockRejectedValue(new Error('gagal'));
    vi.spyOn(window, 'confirm').mockReturnValue(true);
    renderHome();

    await userEvent.click(await screen.findByRole('button', { name: /Hapus Rapat mingguan dari daftar/ }));
    expect((await screen.findByRole('alert')).textContent).toBe('gagal');
    expect(screen.getByText('Rapat mingguan')).toBeTruthy();
  });
});
