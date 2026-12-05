// @vitest-environment jsdom
import { cleanup, render, screen, waitFor } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { MemoryRouter } from 'react-router-dom';
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import type { DeviceNoteItem, DeviceNotePage } from '../types/device';

vi.mock('../api/client', () => ({
  api: { listDeviceNotes: vi.fn(), removeDeviceNote: vi.fn(), listTags: vi.fn(), addTag: vi.fn(), removeTag: vi.fn() },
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
  tags: [],
  ...over,
});

const page = (items: DeviceNoteItem[], total = items.length): DeviceNotePage => ({ items, total, limit: 20, offset: 0 });

const renderHome = () =>
  render(
    <MemoryRouter>
      <HomePage />
    </MemoryRouter>,
  );

beforeEach(() => {
  vi.clearAllMocks();
  vi.mocked(api.listTags).mockResolvedValue({ tags: [] });
});
afterEach(cleanup);

describe('HomePage: tag', () => {
  const tagged = (tags: string[], over: Partial<DeviceNoteItem> = {}) => item({ tags, ...over });

  it('menampilkan tag pada catatan dan filter tag dengan jumlahnya', async () => {
    list.mockResolvedValue(page([tagged(['kerja', 'urgent'])]));
    vi.mocked(api.listTags).mockResolvedValue({
      tags: [
        { tag: 'kerja', count: 3 },
        { tag: 'urgent', count: 1 },
      ],
    });
    renderHome();

    expect(await screen.findByRole('button', { name: 'kerja (3)' })).toBeTruthy();
    expect(screen.getByRole('button', { name: 'urgent (1)' })).toBeTruthy();
    expect(screen.getByRole('button', { name: 'Hapus tag kerja' })).toBeTruthy();
  });

  it('memilih filter tag memuat ulang daftar dengan tag itu, memilih lagi membatalkannya', async () => {
    list.mockResolvedValue(page([tagged(['kerja'])]));
    vi.mocked(api.listTags).mockResolvedValue({ tags: [{ tag: 'kerja', count: 1 }] });
    renderHome();

    const filter = await screen.findByRole('button', { name: 'kerja (1)' });
    await userEvent.click(filter);
    await waitFor(() => expect(list).toHaveBeenLastCalledWith({ limit: 20, tag: 'kerja' }));
    expect(filter.getAttribute('aria-pressed')).toBe('true');

    await userEvent.click(filter);
    await waitFor(() => expect(list).toHaveBeenLastCalledWith({ limit: 20, tag: undefined }));
  });

  it('menambah tag memakai bentuk yang dikembalikan server', async () => {
    list.mockResolvedValue(page([tagged([])]));
    vi.mocked(api.addTag).mockResolvedValue({ tag: 'rapat-penting' });
    renderHome();

    await userEvent.click(await screen.findByRole('button', { name: '+ Tag' }));
    await userEvent.type(screen.getByLabelText('Nama tag'), '#Rapat Penting{Enter}');

    expect(api.addTag).toHaveBeenCalledWith('n1', '#Rapat Penting');
    expect(await screen.findByText('rapat-penting')).toBeTruthy();
    expect(screen.queryByLabelText('Nama tag')).toBeNull(); // kolom isian tertutup setelah sukses
  });

  it('menolak tag tidak valid di klien tanpa memanggil API', async () => {
    list.mockResolvedValue(page([tagged([])]));
    renderHome();

    await userEvent.click(await screen.findByRole('button', { name: '+ Tag' }));
    await userEvent.type(screen.getByLabelText('Nama tag'), 'a,b{Enter}');

    expect(api.addTag).not.toHaveBeenCalled();
    expect((await screen.findByRole('alert')).textContent).toContain('Tag tidak valid');
    expect(screen.getByLabelText('Nama tag')).toBeTruthy(); // tetap terbuka agar bisa diperbaiki
  });

  it('menampilkan error server dan mempertahankan isian saat gagal menambah tag', async () => {
    list.mockResolvedValue(page([tagged([])]));
    vi.mocked(api.addTag).mockRejectedValue(new Error('Maksimal 10 tag per catatan'));
    renderHome();

    await userEvent.click(await screen.findByRole('button', { name: '+ Tag' }));
    await userEvent.type(screen.getByLabelText('Nama tag'), 'baru{Enter}');
    expect((await screen.findByRole('alert')).textContent).toBe('Maksimal 10 tag per catatan');
  });

  it('tombol tambah tag disembunyikan bila sudah 10 tag', async () => {
    list.mockResolvedValue(page([tagged(Array.from({ length: 10 }, (_, i) => `t${i}`))]));
    renderHome();
    await screen.findByText('Rapat mingguan');
    expect(screen.queryByRole('button', { name: '+ Tag' })).toBeNull();
  });

  it('menghapus tag mengeluarkan catatan dari hasil bila tag itu sedang difilter', async () => {
    list.mockResolvedValue(page([tagged(['kerja'])]));
    vi.mocked(api.listTags).mockResolvedValue({ tags: [{ tag: 'kerja', count: 1 }] });
    vi.mocked(api.removeTag).mockResolvedValue({});
    renderHome();

    await userEvent.click(await screen.findByRole('button', { name: 'kerja (1)' }));
    await userEvent.click(await screen.findByRole('button', { name: 'Hapus tag kerja' }));

    expect(api.removeTag).toHaveBeenCalledWith('n1', 'kerja');
    await waitFor(() => expect(screen.queryByText('Rapat mingguan')).toBeNull());
  });

  it('pesan kosong saat filter tag tidak menghasilkan catatan', async () => {
    list.mockResolvedValueOnce(page([tagged(['kerja'])]));
    vi.mocked(api.listTags).mockResolvedValue({ tags: [{ tag: 'kerja', count: 1 }] });
    renderHome();
    const filter = await screen.findByRole('button', { name: 'kerja (1)' });

    list.mockResolvedValueOnce(page([]));
    await userEvent.click(filter);
    expect(await screen.findByText('Tidak ada catatan bertag "kerja".')).toBeTruthy();
  });
});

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
