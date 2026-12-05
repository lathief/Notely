import { EditorSelection, type EditorState, type TransactionSpec } from '@codemirror/state';
import type { EditorView, KeyBinding } from '@codemirror/view';

/** Perintah murni: membaca state, mengembalikan perubahan. Tidak menyentuh DOM, jadi mudah diuji. */
export type Command = (state: EditorState) => TransactionSpec;

/** Pasang/lepas penanda inline (mis. ** untuk tebal) di sekitar setiap seleksi. */
export function toggleInline(before: string, after = before): Command {
  return (state) =>
    state.changeByRange((range) => {
      const doc = state.doc;
      const { from, to } = range;
      const selected = doc.sliceString(from, to);

      // Seleksi sendiri memuat penanda: **teks** → teks
      const selectedIsBold = before.length === 1 && selected.startsWith(before + before);
      if (
        !selectedIsBold &&
        selected.length >= before.length + after.length &&
        selected.startsWith(before) &&
        selected.endsWith(after)
      ) {
        const inner = selected.slice(before.length, selected.length - after.length);
        return { changes: { from, to, insert: inner }, range: EditorSelection.range(from, from + inner.length) };
      }

      // Penanda ada tepat di luar seleksi. Penanda satu karakter yang bagian dari penanda lebih panjang
      // (mis. * di dalam **) tidak dihitung, supaya miring tidak merusak tebal.
      const outerBefore = doc.sliceString(Math.max(0, from - before.length), from);
      const outerAfter = doc.sliceString(to, to + after.length);
      const partOfLonger =
        before.length === 1 &&
        (doc.sliceString(Math.max(0, from - 2), from - 1) === before || doc.sliceString(to + 1, to + 2) === after);
      if (outerBefore === before && outerAfter === after && !partOfLonger) {
        return {
          changes: [
            { from: from - before.length, to: from },
            { from: to, to: to + after.length },
          ],
          range: EditorSelection.range(from - before.length, to - before.length),
        };
      }

      const cursor = from + before.length;
      return {
        changes: [
          { from, insert: before },
          { from: to, insert: after },
        ],
        range: from === to ? EditorSelection.cursor(cursor) : EditorSelection.range(cursor, to + before.length),
      };
    });
}

export type LineKind = 'h1' | 'h2' | 'h3' | 'bullet' | 'ordered' | 'check' | 'quote';

const LINE_PREFIX = /^(\s*)(#{1,6}\s+|[-*+]\s+\[[ xX]\]\s+|[-*+]\s+|\d+[.)]\s+|>\s?)?/;

function kindOf(marker: string | undefined): LineKind | null {
  if (!marker) return null;
  if (marker.startsWith('#')) {
    const level = marker.trim().length;
    return level <= 3 ? (`h${level}` as LineKind) : null;
  }
  if (marker.startsWith('>')) return 'quote';
  if (/^[-*+]\s+\[/.test(marker)) return 'check';
  if (/^[-*+]/.test(marker)) return 'bullet';
  return 'ordered';
}

function markerFor(kind: LineKind, index: number): string {
  switch (kind) {
    case 'h1':
      return '# ';
    case 'h2':
      return '## ';
    case 'h3':
      return '### ';
    case 'bullet':
      return '- ';
    case 'check':
      return '- [ ] ';
    case 'quote':
      return '> ';
    case 'ordered':
      return `${index + 1}. `;
  }
}

/**
 * Beri awalan baris (judul, daftar, kutipan) pada semua baris yang tersentuh seleksi.
 * Bila semua baris sudah berjenis itu, awalan dilepas. Jenis lain diganti. Baris kosong dilewati
 * kecuali seleksinya satu baris saja.
 */
export function toggleLinePrefix(kind: LineKind): Command {
  return (state) => {
    const doc = state.doc;
    const lineNumbers = new Set<number>();
    for (const range of state.selection.ranges) {
      const last = doc.lineAt(range.to).number;
      for (let n = doc.lineAt(range.from).number; n <= last; n++) lineNumbers.add(n);
    }
    let lines = [...lineNumbers].sort((a, b) => a - b).map((n) => doc.line(n));
    if (lines.length > 1) lines = lines.filter((l) => l.text.trim() !== '');

    const parsed = lines.map((line) => {
      const m = LINE_PREFIX.exec(line.text)!;
      return { line, indent: m[1], marker: m[2], kind: kindOf(m[2]) };
    });
    const remove = parsed.length > 0 && parsed.every((p) => p.kind === kind);

    return {
      changes: parsed.map((p, index) => ({
        from: p.line.from + p.indent.length,
        to: p.line.from + p.indent.length + (p.marker?.length ?? 0),
        insert: remove ? '' : markerFor(kind, index),
      })),
    };
  };
}

/** Bungkus baris yang tersentuh seleksi dengan pagar ``` (atau sisipkan blok kosong di kursor). */
export const codeBlock: Command = (state) => {
  const doc = state.doc;
  const range = state.selection.main;
  const first = doc.lineAt(range.from);
  const last = doc.lineAt(range.to);

  if (range.empty && first.text.trim() === '') {
    const insert = '```\n\n```';
    return { changes: { from: first.from, insert }, selection: EditorSelection.cursor(first.from + 4) };
  }
  return {
    changes: [
      { from: first.from, insert: '```\n' },
      { from: last.to, insert: '\n```' },
    ],
  };
};

const URL_LIKE = /^https?:\/\/\S+$/i;

/** [teks](url): seleksi jadi teks, atau bila seleksi berupa URL, jadi tujuan tautan. Bagian yang perlu diisi ikut terseleksi. */
export const insertLink: Command = (state) =>
  state.changeByRange((range) => {
    const selected = state.doc.sliceString(range.from, range.to);
    if (URL_LIKE.test(selected)) {
      return {
        changes: { from: range.from, to: range.to, insert: `[teks](${selected})` },
        range: EditorSelection.range(range.from + 1, range.from + 5),
      };
    }
    const text = selected || 'teks';
    const urlFrom = range.from + text.length + 3;
    return {
      changes: { from: range.from, to: range.to, insert: `[${text}](url)` },
      range: EditorSelection.range(urlFrom, urlFrom + 3),
    };
  });

export function runCommand(view: EditorView, command: Command) {
  view.dispatch(view.state.update(command(view.state), { scrollIntoView: true, userEvent: 'input' }));
  view.focus();
}

const bind = (key: string, command: Command): KeyBinding => ({
  key,
  preventDefault: true,
  run: (view) => {
    runCommand(view, command);
    return true;
  },
});

export const markdownKeymap: KeyBinding[] = [
  bind('Mod-b', toggleInline('**')),
  bind('Mod-i', toggleInline('*')),
  bind('Mod-e', toggleInline('`')),
  bind('Mod-k', insertLink),
];
