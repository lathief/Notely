import { forwardRef, useEffect, useImperativeHandle, useRef } from 'react';
import { defaultKeymap, history, historyKeymap } from '@codemirror/commands';
import { bracketMatching, defaultHighlightStyle, syntaxHighlighting } from '@codemirror/language';
import { Annotation, Compartment, EditorState, Prec, Transaction, type Extension } from '@codemirror/state';
import {
  drawSelection,
  EditorView,
  highlightActiveLine,
  highlightActiveLineGutter,
  keymap,
  type KeyBinding,
  lineNumbers,
  placeholder as placeholderExt,
} from '@codemirror/view';
import { oneDark } from '@codemirror/theme-one-dark';
import { useIsDark } from '../hooks/useTheme';
import { diffChange } from '../lib/editorDiff';
import { loadLanguage } from '../lib/editorLanguage';
import { checkLimits, MAX_CONTENT_BYTES } from '../lib/limits';

export interface CodeEditorHandle {
  getView(): EditorView | null;
}

interface Props {
  value: string;
  onChange: (value: string) => void;
  /** Nama bahasa dari detectFormat (mis. "markdown", "json", "go"). */
  language: string;
  readOnly: boolean;
  ariaLabel: string;
  placeholder?: string;
  /** Dipanggil saat pengetikan atau tempel ditolak karena melewati batas ukuran. */
  onLimit?: (message: string) => void;
  /** Pintasan tambahan (mis. Ctrl+B untuk Markdown). Didahulukan dari keymap bawaan. */
  extraKeymap?: readonly KeyBinding[];
}

// Transaksi bertanda ini berasal dari prop `value` (kolaborator, impor), bukan pengetikan pengguna.
const external = Annotation.define<boolean>();

const shortcutsExtension = (bindings?: readonly KeyBinding[]): Extension =>
  bindings ? Prec.high(keymap.of(bindings)) : [];

const baseTheme = EditorView.theme({
  '&': { height: '100%', fontSize: '16px' },
  '&.cm-focused': { outline: 'none' },
  '.cm-scroller': {
    fontFamily: '"JetBrains Mono", ui-monospace, SFMono-Regular, Menlo, Consolas, monospace',
    lineHeight: '1.65',
    padding: '1rem 0',
  },
  '.cm-gutters': { border: 'none' },
  '.cm-activeLine, .cm-activeLineGutter': { backgroundColor: 'transparent' },
});

const lightTheme: Extension = [
  syntaxHighlighting(defaultHighlightStyle, { fallback: true }),
  EditorView.theme({
    '&': { backgroundColor: '#ffffff', color: '#1e293b' },
    '.cm-gutters': { backgroundColor: '#f8fafc', color: '#94a3b8' },
    '.cm-activeLine, .cm-activeLineGutter': { backgroundColor: '#f1f5f9' },
    '.cm-cursor': { borderLeftColor: '#0f172a' },
  }),
];

const darkTheme: Extension = [
  oneDark,
  // Samakan dengan dark:bg-slate-900 pada halaman. Prec.highest karena oneDark memakai selektor yang sama.
  Prec.highest(
    EditorView.theme(
      {
        '&': { backgroundColor: '#0f172a' },
        '.cm-gutters': { backgroundColor: '#0f172a', color: '#64748b' },
        '.cm-activeLine, .cm-activeLineGutter': { backgroundColor: '#1e293b' },
      },
      { dark: true },
    ),
  ),
];

const CodeEditor = forwardRef<CodeEditorHandle, Props>(function CodeEditor(
  { value, onChange, language, readOnly, ariaLabel, placeholder, onLimit, extraKeymap },
  ref,
) {
  const host = useRef<HTMLDivElement>(null);
  const viewRef = useRef<EditorView | null>(null);
  const compartments = useRef({
    language: new Compartment(),
    theme: new Compartment(),
    readOnly: new Compartment(),
    shortcuts: new Compartment(),
  });
  // Callback terbaru tanpa membuat ulang editor
  const latest = useRef({ onChange, onLimit });
  latest.current = { onChange, onLimit };
  const dark = useIsDark();

  useImperativeHandle(ref, () => ({ getView: () => viewRef.current }), []);

  // Editor dibuat sekali. `value` awal dipakai sebagai dokumen awal, perubahan berikutnya disinkronkan di effect lain.
  useEffect(() => {
    const c = compartments.current;
    const limitFilter = EditorState.transactionFilter.of((tr) => {
      if (!tr.docChanged || tr.annotation(external)) return tr;
      // Satu unit UTF-16 paling banyak 3 byte, jadi dokumen sependek ini pasti muat tanpa di-encode
      if (tr.newDoc.length * 3 <= MAX_CONTENT_BYTES) return tr;
      const message = checkLimits('', tr.newDoc.toString());
      if (!message) return tr;
      latest.current.onLimit?.(message);
      return [];
    });

    const view = new EditorView({
      parent: host.current!,
      state: EditorState.create({
        doc: value,
        extensions: [
          lineNumbers(),
          highlightActiveLineGutter(),
          highlightActiveLine(),
          history(),
          drawSelection(),
          bracketMatching(),
          EditorView.lineWrapping,
          keymap.of([...defaultKeymap, ...historyKeymap]),
          limitFilter,
          baseTheme,
          c.theme.of(dark ? darkTheme : lightTheme),
          c.shortcuts.of(shortcutsExtension(extraKeymap)),
          c.language.of([]),
          c.readOnly.of(EditorState.readOnly.of(readOnly)),
          EditorView.contentAttributes.of({ 'aria-label': ariaLabel }),
          placeholder ? placeholderExt(placeholder) : [],
          EditorView.updateListener.of((update) => {
            if (!update.docChanged || update.transactions.some((t) => t.annotation(external))) return;
            latest.current.onChange(update.state.doc.toString());
          }),
        ],
      }),
    });
    viewRef.current = view;
    return () => {
      view.destroy();
      viewRef.current = null;
    };
    // Sengaja hanya saat mount; perubahan prop disinkronkan lewat effect di bawah.
  }, []);

  // Sinkronkan dokumen dari luar dengan perubahan minimal agar kursor pengguna tetap pada tempatnya.
  useEffect(() => {
    const view = viewRef.current;
    if (!view) return;
    const change = diffChange(view.state.doc.toString(), value);
    if (!change) return;
    view.dispatch({
      changes: change,
      annotations: [external.of(true), Transaction.addToHistory.of(false)],
    });
  }, [value]);

  useEffect(() => {
    viewRef.current?.dispatch({
      effects: compartments.current.theme.reconfigure(dark ? darkTheme : lightTheme),
    });
  }, [dark]);

  useEffect(() => {
    viewRef.current?.dispatch({ effects: compartments.current.shortcuts.reconfigure(shortcutsExtension(extraKeymap)) });
  }, [extraKeymap]);

  useEffect(() => {
    viewRef.current?.dispatch({
      effects: compartments.current.readOnly.reconfigure(EditorState.readOnly.of(readOnly)),
    });
  }, [readOnly]);

  // Bahasa dimuat async. `cancelled` mencegah hasil yang basi menimpa pilihan terbaru.
  useEffect(() => {
    let cancelled = false;
    void loadLanguage(language).then((ext) => {
      if (cancelled) return;
      viewRef.current?.dispatch({ effects: compartments.current.language.reconfigure(ext ?? []) });
    });
    return () => {
      cancelled = true;
    };
  }, [language]);

  return <div ref={host} className="h-full w-full overflow-hidden" />;
});

export default CodeEditor;
