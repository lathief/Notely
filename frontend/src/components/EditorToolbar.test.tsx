// @vitest-environment jsdom
import { cleanup, render, screen } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { EditorSelection, EditorState } from '@codemirror/state';
import { EditorView } from '@codemirror/view';
import { afterEach, describe, expect, it, vi } from 'vitest';
import EditorToolbar from './EditorToolbar';

afterEach(cleanup);

function makeView(doc: string, from = 0, to = from) {
  return new EditorView({
    state: EditorState.create({ doc, selection: EditorSelection.range(from, to) }),
    parent: document.body,
  });
}

function setup(props: Partial<React.ComponentProps<typeof EditorToolbar>> = {}, view: EditorView | null = null) {
  const onDownload = vi.fn();
  const onOpenFile = vi.fn();
  render(<EditorToolbar getView={() => view} editable markdown onOpenFile={onOpenFile} onDownload={onDownload} {...props} />);
  return { onDownload, onOpenFile };
}

describe('EditorToolbar', () => {
  it('tombol format Markdown mengubah dokumen pada seleksi', async () => {
    const view = makeView('halo dunia', 5, 10);
    setup({}, view);
    await userEvent.click(screen.getByLabelText('Tebal'));
    expect(view.state.doc.toString()).toBe('halo **dunia**');
    await userEvent.click(screen.getByLabelText('Judul 2'));
    expect(view.state.doc.toString()).toBe('## halo **dunia**');
    view.destroy();
  });

  it('undo dan redo bekerja lewat riwayat editor', async () => {
    const { history } = await import('@codemirror/commands');
    const view = new EditorView({ state: EditorState.create({ doc: 'a', extensions: [history()] }), parent: document.body });
    setup({}, view);
    view.dispatch({ changes: { from: 1, insert: 'b' }, userEvent: 'input.type' });
    await userEvent.click(screen.getByLabelText('Urungkan'));
    expect(view.state.doc.toString()).toBe('a');
    await userEvent.click(screen.getByLabelText('Ulangi'));
    expect(view.state.doc.toString()).toBe('ab');
    view.destroy();
  });

  it('tanpa mode Markdown hanya undo/redo, Buka file, dan Unduh yang tampil', () => {
    setup({ markdown: false });
    expect(screen.queryByLabelText('Tebal')).toBeNull();
    expect(screen.getByLabelText('Urungkan')).toBeTruthy();
    expect(screen.getByText('Buka file')).toBeTruthy();
  });

  it('mode hanya-baca: hanya Unduh', () => {
    setup({ editable: false, onOpenFile: undefined });
    expect(screen.queryByLabelText('Urungkan')).toBeNull();
    expect(screen.queryByLabelText('Tebal')).toBeNull();
    expect(screen.queryByText('Buka file')).toBeNull();
    expect(screen.getByText('Unduh')).toBeTruthy();
  });

  it('tombol Buka file dan Unduh memanggil callback', async () => {
    const { onDownload, onOpenFile } = setup();
    await userEvent.click(screen.getByText('Unduh'));
    await userEvent.click(screen.getByText('Buka file'));
    expect(onDownload).toHaveBeenCalledTimes(1);
    expect(onOpenFile).toHaveBeenCalledTimes(1);
  });

  it('tidak error bila editor belum tersedia', async () => {
    setup({}, null);
    await userEvent.click(screen.getByLabelText('Tebal'));
  });
});
