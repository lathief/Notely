// @vitest-environment jsdom
import { cleanup, render, screen } from '@testing-library/react';
import { MemoryRouter, Route, Routes } from 'react-router-dom';
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';

vi.mock('../api/client', () => ({ api: { createNote: vi.fn() }, ApiError: class extends Error {} }));

import { api } from '../api/client';
import NewNotePage from './NewNotePage';

const createNote = vi.mocked(api.createNote);

const renderPage = () =>
  render(
    <MemoryRouter initialEntries={['/new']}>
      <Routes>
        <Route path="/new" element={<NewNotePage />} />
        <Route path="/e/:slug" element={<p>editor terbuka</p>} />
      </Routes>
    </MemoryRouter>,
  );

beforeEach(() => vi.clearAllMocks());
afterEach(cleanup);

describe('NewNotePage', () => {
  it('membuat catatan lalu membuka halaman edit', async () => {
    createNote.mockResolvedValue({ edit_slug: 'ABC', view_slug: 'XYZ' } as never);
    renderPage();
    expect(await screen.findByText('editor terbuka')).toBeTruthy();
    expect(createNote).toHaveBeenCalledTimes(1);
  });

  it('menampilkan pesan error dan tombol coba lagi bila gagal', async () => {
    createNote.mockRejectedValue(new Error('Terlalu banyak permintaan, coba lagi sebentar.'));
    renderPage();
    expect((await screen.findByRole('alert')).textContent).toContain('Terlalu banyak permintaan');
    expect(screen.getByRole('button', { name: 'Coba lagi' })).toBeTruthy();
  });
});
