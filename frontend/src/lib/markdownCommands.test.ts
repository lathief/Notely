import { EditorSelection, EditorState } from '@codemirror/state';
import { describe, expect, it } from 'vitest';
import { codeBlock, insertLink, toggleInline, toggleLinePrefix, type Command } from './markdownCommands';

/** Terapkan perintah pada dokumen dengan seleksi [from, to], kembalikan teks dan seleksi hasilnya. */
function run(command: Command, doc: string, from = 0, to = from) {
  const state = EditorState.create({ doc, selection: EditorSelection.range(from, to) });
  const next = state.update(command(state)).state;
  const sel = next.selection.main;
  return { text: next.doc.toString(), from: sel.from, to: sel.to, selected: next.doc.sliceString(sel.from, sel.to) };
}

describe('toggleInline', () => {
  it('membungkus seleksi dan mempertahankan seleksi pada teks', () => {
    const r = run(toggleInline('**'), 'halo dunia', 5, 10);
    expect(r.text).toBe('halo **dunia**');
    expect(r.selected).toBe('dunia');
  });

  it('tanpa seleksi menyisipkan penanda dengan kursor di tengah', () => {
    const r = run(toggleInline('**'), 'halo ', 5);
    expect(r.text).toBe('halo ****');
    expect(r.from).toBe(7);
    expect(r.to).toBe(7);
  });

  it('melepas penanda bila seleksi berada di dalamnya', () => {
    const r = run(toggleInline('**'), 'halo **dunia**', 7, 12);
    expect(r.text).toBe('halo dunia');
    expect(r.selected).toBe('dunia');
  });

  it('melepas penanda bila seleksi memuat penandanya', () => {
    const r = run(toggleInline('**'), 'halo **dunia**', 5, 14);
    expect(r.text).toBe('halo dunia');
  });

  it('toggle dua kali mengembalikan teks semula', () => {
    const once = run(toggleInline('`'), 'kode', 0, 4);
    const twice = run(toggleInline('`'), once.text, once.from, once.to);
    expect(twice.text).toBe('kode');
  });

  it('miring di dalam tebal tidak merusak tebal', () => {
    const r = run(toggleInline('*'), '**dunia**', 2, 7);
    expect(r.text).toBe('***dunia***');
  });

  it('miring dilepas tanpa menyentuh teks lain', () => {
    expect(run(toggleInline('*'), 'a *b* c', 3, 4).text).toBe('a b c');
  });

  it('bekerja pada banyak seleksi sekaligus', () => {
    const state = EditorState.create({
      doc: 'satu dua',
      selection: EditorSelection.create([EditorSelection.range(0, 4), EditorSelection.range(5, 8)]),
      extensions: [EditorState.allowMultipleSelections.of(true)],
    });
    expect(state.update(toggleInline('**')(state)).state.doc.toString()).toBe('**satu** **dua**');
  });
});

describe('toggleLinePrefix', () => {
  it('menambah judul pada baris kursor', () => {
    expect(run(toggleLinePrefix('h2'), 'Judul', 2).text).toBe('## Judul');
  });

  it('mengganti tingkat judul dan melepasnya bila sama', () => {
    expect(run(toggleLinePrefix('h1'), '## Judul', 3).text).toBe('# Judul');
    expect(run(toggleLinePrefix('h2'), '## Judul', 3).text).toBe('Judul');
  });

  it('daftar poin pada beberapa baris, melewati baris kosong', () => {
    expect(run(toggleLinePrefix('bullet'), 'a\n\nb', 0, 4).text).toBe('- a\n\n- b');
  });

  it('daftar bernomor memberi nomor berurutan', () => {
    expect(run(toggleLinePrefix('ordered'), 'a\nb\nc', 0, 5).text).toBe('1. a\n2. b\n3. c');
  });

  it('mengganti jenis daftar dan melepasnya', () => {
    expect(run(toggleLinePrefix('check'), '- a\n- b', 0, 7).text).toBe('- [ ] a\n- [ ] b');
    expect(run(toggleLinePrefix('bullet'), '- [ ] a', 3).text).toBe('- a');
    expect(run(toggleLinePrefix('bullet'), '- a\n- b', 0, 7).text).toBe('a\nb');
  });

  it('mempertahankan indentasi daftar', () => {
    expect(run(toggleLinePrefix('bullet'), '  a', 3).text).toBe('  - a');
  });

  it('kutipan ditambah dan dilepas', () => {
    expect(run(toggleLinePrefix('quote'), 'teks', 0).text).toBe('> teks');
    expect(run(toggleLinePrefix('quote'), '> teks', 3).text).toBe('teks');
  });

  it('baris kosong tunggal tetap diberi awalan', () => {
    expect(run(toggleLinePrefix('bullet'), '', 0).text).toBe('- ');
  });
});

describe('codeBlock', () => {
  it('membungkus baris terseleksi dengan pagar', () => {
    expect(run(codeBlock, 'a\nb\nc', 2, 3).text).toBe('a\n```\nb\n```\nc');
  });

  it('di baris kosong menyisipkan blok dan menaruh kursor di dalamnya', () => {
    const r = run(codeBlock, '', 0);
    expect(r.text).toBe('```\n\n```');
    expect(r.from).toBe(4);
  });
});

describe('insertLink', () => {
  it('seleksi menjadi teks tautan dan "url" terseleksi', () => {
    const r = run(insertLink, 'lihat notely', 6, 12);
    expect(r.text).toBe('lihat [notely](url)');
    expect(r.selected).toBe('url');
  });

  it('tanpa seleksi memakai teks bawaan', () => {
    const r = run(insertLink, '', 0);
    expect(r.text).toBe('[teks](url)');
    expect(r.selected).toBe('url');
  });

  it('seleksi berupa URL menjadi tujuan tautan dan "teks" terseleksi', () => {
    const r = run(insertLink, 'https://example.com', 0, 19);
    expect(r.text).toBe('[teks](https://example.com)');
    expect(r.selected).toBe('teks');
  });
});
