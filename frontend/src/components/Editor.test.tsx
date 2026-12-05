// @vitest-environment jsdom
import { cleanup, render, screen } from '@testing-library/react';
import { afterEach, describe, expect, it, vi } from 'vitest';
import Editor from './Editor';

afterEach(cleanup);

const baseProps = {
  title: 'Catatan',
  content: 'isi',
  accessMode: 'EDIT' as const,
  connected: true,
  activeUsers: 1,
  syncStatus: 'SAVED' as const,
  onTitleChange: vi.fn(),
  onContentChange: vi.fn(),
  onReplaceAll: vi.fn(),
  onOpenShare: vi.fn(),
  onCreateNew: vi.fn(),
};

describe('Editor', () => {
  it('menampilkan notice sebagai alert', () => {
    render(<Editor {...baseProps} notice="Isi catatan melebihi batas 1 MiB." />);
    expect(screen.getByRole('alert').textContent).toBe('Isi catatan melebihi batas 1 MiB.');
  });

  it('tanpa notice tidak ada alert', () => {
    render(<Editor {...baseProps} />);
    expect(screen.queryByRole('alert')).toBeNull();
  });

  it('toolbar Markdown tampil untuk catatan Markdown dan teks, tidak untuk JSON', () => {
    const { rerender } = render(<Editor {...baseProps} title="a.md" />);
    expect(screen.getByLabelText('Tebal')).toBeTruthy();
    rerender(<Editor {...baseProps} title="a.json" content="{}" />);
    expect(screen.queryByLabelText('Tebal')).toBeNull();
    expect(screen.getByLabelText('Urungkan')).toBeTruthy();
  });

  it('mode hanya-baca menyembunyikan tombol Bagikan dan Buka file', () => {
    render(<Editor {...baseProps} accessMode="VIEW" />);
    expect(screen.queryByText('Bagikan')).toBeNull();
    expect(screen.queryByText('Buka file')).toBeNull();
    expect(screen.getByText('Hanya baca')).toBeTruthy();
  });
});
