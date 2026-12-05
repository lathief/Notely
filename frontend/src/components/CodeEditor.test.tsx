// @vitest-environment jsdom
import { act, cleanup, render } from '@testing-library/react';
import { undo } from '@codemirror/commands';
import { createRef } from 'react';
import { afterEach, describe, expect, it, vi } from 'vitest';
import { MAX_CONTENT_BYTES } from '../lib/limits';
import CodeEditor, { type CodeEditorHandle } from './CodeEditor';

afterEach(cleanup);

function setup(props: Partial<React.ComponentProps<typeof CodeEditor>> = {}) {
  const ref = createRef<CodeEditorHandle>();
  const onChange = vi.fn();
  const onLimit = vi.fn();
  const ui = (p: Partial<React.ComponentProps<typeof CodeEditor>>) => (
    <CodeEditor ref={ref} value="halo" onChange={onChange} onLimit={onLimit} language="markdown" readOnly={false} ariaLabel="Isi" {...p} />
  );
  const utils = render(ui(props));
  const doc = () => ref.current!.getView()!.state.doc.toString();
  return { ...utils, ref, onChange, onLimit, doc, rerenderWith: (p: Partial<React.ComponentProps<typeof CodeEditor>>) => utils.rerender(ui({ ...props, ...p })) };
}

describe('CodeEditor', () => {
  it('menampilkan nilai awal dan memberi aria-label pada area edit', () => {
    const { doc, container } = setup();
    expect(doc()).toBe('halo');
    expect(container.querySelector('[aria-label="Isi"]')).not.toBeNull();
  });

  it('perubahan dari pengguna memanggil onChange dengan isi penuh', () => {
    const { ref, onChange } = setup();
    act(() => ref.current!.getView()!.dispatch({ changes: { from: 4, insert: '!' }, userEvent: 'input.type' }));
    expect(onChange).toHaveBeenCalledWith('halo!');
  });

  it('perubahan prop value menyinkronkan dokumen tanpa memanggil onChange', () => {
    const { rerenderWith, doc, onChange } = setup();
    rerenderWith({ value: 'halo dunia' });
    expect(doc()).toBe('halo dunia');
    expect(onChange).not.toHaveBeenCalled();
  });

  it('sinkronisasi dari luar mempertahankan posisi kursor di bagian yang tidak berubah', () => {
    const { rerenderWith, ref } = setup({ value: 'halo dunia' });
    act(() => ref.current!.getView()!.dispatch({ selection: { anchor: 10 } })); // di akhir teks
    rerenderWith({ value: 'HALO dunia' });
    expect(ref.current!.getView()!.state.selection.main.head).toBe(10);
  });

  it('perubahan dari luar tidak masuk riwayat undo', () => {
    const { rerenderWith, ref, doc } = setup();
    rerenderWith({ value: 'dari kolaborator' });
    // riwayat kosong: undo lokal tidak boleh membatalkan perubahan kolaborator
    expect(undo(ref.current!.getView()!)).toBe(false);
    expect(doc()).toBe('dari kolaborator');

    act(() => ref.current!.getView()!.dispatch({ changes: { from: 0, insert: '>' }, userEvent: 'input.type' }));
    expect(undo(ref.current!.getView()!)).toBe(true);
    expect(doc()).toBe('dari kolaborator');
  });

  it('readOnly mengikuti prop', () => {
    const { rerenderWith, ref } = setup({ readOnly: true });
    expect(ref.current!.getView()!.state.readOnly).toBe(true);
    rerenderWith({ readOnly: false });
    expect(ref.current!.getView()!.state.readOnly).toBe(false);
  });

  it('menolak masukan pengguna di atas 1 MiB dan melapor lewat onLimit', () => {
    const { ref, onChange, onLimit, doc } = setup();
    act(() => {
      ref.current!.getView()!.dispatch({
        changes: { from: 4, insert: 'a'.repeat(MAX_CONTENT_BYTES) },
        userEvent: 'input.paste',
      });
    });
    expect(doc()).toBe('halo');
    expect(onChange).not.toHaveBeenCalled();
    expect(onLimit).toHaveBeenCalledWith(expect.stringContaining('1 MiB'));
  });
});
