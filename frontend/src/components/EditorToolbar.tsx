import { redo, undo } from '@codemirror/commands';
import type { EditorView } from '@codemirror/view';
import {
  codeBlock,
  insertLink,
  runCommand,
  toggleInline,
  toggleLinePrefix,
  type Command,
} from '../lib/markdownCommands';
import { btnGhost, btnTool } from '../lib/ui';

interface Props {
  getView: () => EditorView | null;
  /** Mode Tulis pada catatan yang boleh diedit: tombol undo/redo dan format aktif. */
  editable: boolean;
  /** Tampilkan tombol format Markdown. */
  markdown: boolean;
  /** Tidak diberikan = tombol Buka file disembunyikan (mode hanya-baca). */
  onOpenFile?: () => void;
  onDownload: () => void;
}

interface Item {
  label: string;
  title: string;
  text: string;
  className?: string;
  run: (view: EditorView) => void;
}

const cmd =
  (command: Command) =>
  (view: EditorView) =>
    runCommand(view, command);

const FORMAT_GROUPS: Item[][] = [
  [
    { label: 'Tebal', title: 'Tebal (Ctrl+B)', text: 'B', className: 'font-bold', run: cmd(toggleInline('**')) },
    { label: 'Miring', title: 'Miring (Ctrl+I)', text: 'I', className: 'italic', run: cmd(toggleInline('*')) },
    { label: 'Kode', title: 'Kode inline (Ctrl+E)', text: '<>', className: 'font-mono', run: cmd(toggleInline('`')) },
    { label: 'Tautan', title: 'Tautan (Ctrl+K)', text: 'Link', run: cmd(insertLink) },
  ],
  [
    { label: 'Judul 1', title: 'Judul 1', text: 'H1', run: cmd(toggleLinePrefix('h1')) },
    { label: 'Judul 2', title: 'Judul 2', text: 'H2', run: cmd(toggleLinePrefix('h2')) },
    { label: 'Judul 3', title: 'Judul 3', text: 'H3', run: cmd(toggleLinePrefix('h3')) },
  ],
  [
    { label: 'Daftar poin', title: 'Daftar poin', text: '• List', run: cmd(toggleLinePrefix('bullet')) },
    { label: 'Daftar bernomor', title: 'Daftar bernomor', text: '1. List', run: cmd(toggleLinePrefix('ordered')) },
    { label: 'Daftar centang', title: 'Daftar centang', text: '☑ List', run: cmd(toggleLinePrefix('check')) },
    { label: 'Kutipan', title: 'Kutipan', text: '❝', run: cmd(toggleLinePrefix('quote')) },
    { label: 'Blok kode', title: 'Blok kode', text: '{ }', className: 'font-mono', run: cmd(codeBlock) },
  ],
];

const HISTORY_GROUP: Item[] = [
  { label: 'Urungkan', title: 'Urungkan (Ctrl+Z)', text: '↶', run: (v) => void (undo(v), v.focus()) },
  { label: 'Ulangi', title: 'Ulangi (Ctrl+Shift+Z)', text: '↷', run: (v) => void (redo(v), v.focus()) },
];

export default function EditorToolbar({ getView, editable, markdown, onOpenFile, onDownload }: Props) {
  const button = (item: Item) => (
    <button
      key={item.label}
      type="button"
      aria-label={item.label}
      title={item.title}
      // mousedown default memindahkan fokus dari editor dan menghapus seleksi
      onMouseDown={(e) => e.preventDefault()}
      onClick={() => {
        const view = getView();
        if (view) item.run(view);
      }}
      className={`${btnTool} ${item.className ?? ''}`}
    >
      {item.text}
    </button>
  );

  const group = (items: Item[], key: string) => (
    <div key={key} role="group" className="flex items-center gap-1">
      {items.map(button)}
    </div>
  );

  return (
    <div
      role="toolbar"
      aria-label="Alat editor"
      className="flex flex-wrap items-center gap-x-3 gap-y-1 border-b border-slate-100 px-4 py-2 text-xs dark:border-slate-800 md:px-8"
    >
      {editable && group(HISTORY_GROUP, 'history')}
      {editable && markdown && FORMAT_GROUPS.map((items, i) => group(items, `fmt${i}`))}
      <div className="ml-auto flex items-center gap-2">
        {onOpenFile && (
          <button type="button" onClick={onOpenFile} className={btnGhost}>
            Buka file
          </button>
        )}
        <button type="button" onClick={onDownload} className={btnGhost}>
          Unduh
        </button>
      </div>
    </div>
  );
}
