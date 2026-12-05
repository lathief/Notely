import { useEffect, useRef, useState } from 'react';
import type { AccessMode } from '../types/note';
import type { SyncStatus } from '../hooks/useCollabNote';
import { detectFormat, downloadFileName, IMPORT_ACCEPT } from '../lib/noteFormat';
import { checkLimits, MAX_TITLE_CHARS } from '../lib/limits';
import PreviewPane from './PreviewPane';

interface Props {
  title: string;
  content: string;
  accessMode: AccessMode;
  connected: boolean;
  activeUsers: number;
  syncStatus: SyncStatus;
  onTitleChange: (value: string) => void;
  onContentChange: (value: string) => void;
  onReplaceAll: (title: string, content: string) => void;
  onOpenShare: () => void;
  onCreateNew: () => void;
  /** Pesan error dari halaman (mis. batas ukuran terlampaui atau gagal membuat catatan). */
  notice?: string | null;
}

const SYNC_LABEL: Record<SyncStatus, string> = {
  IDLE: 'Menunggu',
  SYNCING: 'Menyimpan...',
  SAVED: 'Tersimpan',
  OFFLINE: 'Offline, mencoba ulang',
};

const SYNC_COLOR: Record<SyncStatus, string> = {
  IDLE: 'bg-slate-400',
  SYNCING: 'bg-amber-400',
  SAVED: 'bg-emerald-500',
  OFFLINE: 'bg-rose-500',
};

type ViewMode = 'edit' | 'preview';

export default function Editor({
  title,
  content,
  accessMode,
  connected,
  activeUsers,
  syncStatus,
  onTitleChange,
  onContentChange,
  onReplaceAll,
  onOpenShare,
  onCreateNew,
  notice,
}: Props) {
  const [copied, setCopied] = useState(false);
  const [importError, setImportError] = useState<string | null>(null);
  const [view, setView] = useState<ViewMode>('edit');
  const textareaRef = useRef<HTMLTextAreaElement>(null);
  const fileRef = useRef<HTMLInputElement>(null);
  const autoPreviewed = useRef(false);
  const readonly = accessMode !== 'EDIT';
  const format = detectFormat(title, content);

  useEffect(() => {
    if (!copied) return;
    const timer = window.setTimeout(() => setCopied(false), 2000);
    return () => window.clearTimeout(timer);
  }, [copied]);

  // Halaman hanya-baca membuka pratinjau lebih dulu bila isinya berformat (md/json/csv/kode).
  useEffect(() => {
    if (autoPreviewed.current || !readonly || content.trim() === '') return;
    autoPreviewed.current = true;
    if (format.id !== 'text') setView('preview');
  }, [readonly, content, format.id]);

  useEffect(() => {
    if (!importError) return;
    const timer = window.setTimeout(() => setImportError(null), 6000);
    return () => window.clearTimeout(timer);
  }, [importError]);

  const replaceRange = (start: number, end: number, replacement: string) => {
    const next = `${content.slice(0, start)}${replacement}${content.slice(end)}`;
    onContentChange(next);
    requestAnimationFrame(() => {
      const el = textareaRef.current;
      if (!el) return;
      el.focus();
      const pos = start + replacement.length;
      el.setSelectionRange(pos, pos);
    });
  };

  const wrapSelection = (before: string, after: string) => {
    if (readonly) return;
    const el = textareaRef.current;
    if (!el) return;
    const start = el.selectionStart;
    const end = el.selectionEnd;
    const selected = content.slice(start, end);
    replaceRange(start, end, `${before}${selected}${after}`);
  };

  const insertLine = (prefix: string) => {
    if (readonly) return;
    const el = textareaRef.current;
    if (!el) return;
    const pos = el.selectionStart;
    const needsNewline = pos > 0 && content[pos - 1] !== '\n';
    const insert = `${needsNewline ? '\n' : ''}${prefix}`;
    replaceRange(pos, pos, insert);
  };

  const copyContent = async () => {
    try {
      await navigator.clipboard.writeText(title ? `# ${title}\n\n${content}` : content);
      setCopied(true);
    } catch {
      /* clipboard tidak tersedia di konteks non-secure */
    }
  };

  const importFile = async (file: File | undefined) => {
    if (!file || readonly) return;
    const reset = () => {
      if (fileRef.current) fileRef.current.value = '';
    };
    const text = (await file.text()).replace(/\r\n?/g, '\n');
    const name = [...file.name].slice(0, MAX_TITLE_CHARS).join('');
    // Cek batas sebelum menanyakan konfirmasi, supaya pengguna tidak setuju mengganti isi lalu ditolak.
    const limitError = checkLimits(name, text);
    if (limitError) {
      setImportError(`File tidak dapat dibuka. ${limitError}`);
      reset();
      return;
    }
    setImportError(null);
    if (content.trim() !== '' && !window.confirm('Ganti isi catatan dengan isi file ini?')) {
      reset();
      return;
    }
    onReplaceAll(name, text);
    setView('edit');
    reset();
  };

  const downloadContent = () => {
    const blob = new Blob([content], { type: 'text/plain;charset=utf-8' });
    const url = URL.createObjectURL(blob);
    const link = document.createElement('a');
    link.href = url;
    link.download = downloadFileName(title, format);
    document.body.appendChild(link);
    link.click();
    link.remove();
    URL.revokeObjectURL(url);
  };

  const viewButton = (mode: ViewMode, label: string) => (
    <button
      onClick={() => setView(mode)}
      aria-pressed={view === mode}
      className={
        view === mode
          ? 'rounded-md bg-slate-900 px-3 py-1 text-xs font-semibold text-white'
          : 'rounded-md px-3 py-1 text-xs font-medium text-slate-600 hover:bg-slate-100'
      }
    >
      {label}
    </button>
  );

  return (
    <div className="flex h-screen flex-col bg-white">
      <header className="shrink-0 border-b border-slate-200 bg-white">
        <div className="flex items-center gap-3 px-4 py-3 md:px-8">
          <div className="flex h-9 w-9 shrink-0 items-center justify-center rounded-lg bg-slate-900 font-mono text-sm font-bold text-white">
            N
          </div>
          <input
            value={title}
            onChange={(e) => onTitleChange(e.target.value)}
            readOnly={readonly}
            placeholder="Untitled Note"
            className="min-w-0 flex-1 truncate border-none bg-transparent text-lg font-semibold text-slate-900 placeholder:text-slate-400 focus:outline-none"
          />
          {readonly && (
            <span className="shrink-0 rounded-full bg-slate-200 px-2 py-0.5 text-xs font-medium text-slate-700">Hanya baca</span>
          )}
          {!readonly && (
            <button
              onClick={onOpenShare}
              className="shrink-0 rounded-lg bg-slate-900 px-4 py-1.5 text-xs font-semibold text-white hover:bg-slate-700"
            >
              Bagikan
            </button>
          )}
        </div>

        <div className="flex flex-wrap items-center gap-2 border-t border-slate-100 px-4 py-2 md:px-8">
          <div className="flex shrink-0 items-center gap-0.5 rounded-lg border border-slate-200 p-0.5">
            {viewButton('edit', 'Tulis')}
            {viewButton('preview', 'Pratinjau')}
          </div>
          <span className="shrink-0 rounded-full border border-slate-200 bg-slate-50 px-2 py-0.5 text-[11px] font-medium text-slate-600">
            {format.label}
          </span>
          <div className="flex items-center gap-2 text-xs text-slate-500">
            <span className={`h-2 w-2 rounded-full ${connected ? 'bg-emerald-500' : 'bg-slate-300'}`} />
            <span>{connected ? `${activeUsers} aktif` : 'terputus'}</span>
            {!readonly && (
              <>
                <span className={`h-2 w-2 rounded-full ${SYNC_COLOR[syncStatus]}`} />
                <span className="whitespace-nowrap">{SYNC_LABEL[syncStatus]}</span>
              </>
            )}
          </div>

          <div className="ml-auto flex flex-wrap items-center gap-2">
            {!readonly && (
              <>
                <input
                  ref={fileRef}
                  type="file"
                  accept={IMPORT_ACCEPT}
                  className="hidden"
                  onChange={(e) => void importFile(e.target.files?.[0])}
                />
                <button
                  onClick={() => fileRef.current?.click()}
                  className="rounded-lg border border-slate-200 px-3 py-1.5 text-xs font-medium text-slate-600 hover:bg-slate-50"
                >
                  Buka file
                </button>
              </>
            )}
            <button
              onClick={downloadContent}
              className="rounded-lg border border-slate-200 px-3 py-1.5 text-xs font-medium text-slate-600 hover:bg-slate-50"
            >
              Unduh
            </button>
            <button
              onClick={onCreateNew}
              className="rounded-lg border border-slate-200 px-3 py-1.5 text-xs font-medium text-slate-600 hover:bg-slate-50"
            >
              Buat catatan
            </button>
            <button
              onClick={copyContent}
              className="rounded-lg border border-slate-200 px-3 py-1.5 text-xs font-medium text-slate-600 hover:bg-slate-50"
            >
              {copied ? 'Disalin' : 'Salin'}
            </button>
          </div>
        </div>
      </header>

      {(notice ?? importError) && (
        <div role="alert" className="border-b border-rose-200 bg-rose-50 px-4 py-2 text-xs text-rose-700 md:px-8">
          {notice ?? importError}
        </div>
      )}

      {!readonly && view === 'edit' && (
        <div className="flex gap-2 border-b border-slate-100 px-4 py-2 text-xs md:px-8">
          <button
            onClick={() => wrapSelection('**', '**')}
            className="rounded border border-slate-200 px-2 py-1 font-bold text-slate-600 hover:bg-slate-50"
          >
            B
          </button>
          <button
            onClick={() => wrapSelection('*', '*')}
            className="rounded border border-slate-200 px-2 py-1 italic text-slate-600 hover:bg-slate-50"
          >
            I
          </button>
          <button
            onClick={() => wrapSelection('`', '`')}
            className="rounded border border-slate-200 px-2 py-1 font-mono text-slate-600 hover:bg-slate-50"
          >
            {'<>'}
          </button>
          <button
            onClick={() => insertLine('- ')}
            className="rounded border border-slate-200 px-2 py-1 text-slate-600 hover:bg-slate-50"
          >
            List
          </button>
          <button
            onClick={() => insertLine('## ')}
            className="rounded border border-slate-200 px-2 py-1 text-slate-600 hover:bg-slate-50"
          >
            H2
          </button>
          <button
            onClick={() => insertLine('```\n')}
            className="rounded border border-slate-200 px-2 py-1 font-mono text-slate-600 hover:bg-slate-50"
          >
            Kode
          </button>
        </div>
      )}

      <main className={`relative min-h-0 flex-1 ${view === 'preview' ? 'overflow-y-auto bg-white' : ''}`}>
        {view === 'preview' ? (
          <PreviewPane content={content} format={format} />
        ) : (
          <>
            <textarea
              ref={textareaRef}
              value={content}
              onChange={(e) => onContentChange(e.target.value)}
              readOnly={readonly}
              spellCheck={false}
              aria-label={readonly ? 'Isi catatan (hanya baca)' : 'Isi catatan'}
              placeholder=" "
              className="peer h-full w-full resize-none bg-white p-6 font-mono text-base leading-relaxed text-slate-800 focus:outline-none md:p-10"
            />
            {content === '' && (
              <div
                aria-hidden="true"
                className="pointer-events-none absolute left-6 top-6 hidden font-mono text-base leading-relaxed text-slate-500 peer-placeholder-shown:block md:left-10 md:top-10"
              >
                {readonly ? 'Catatan ini kosong.' : 'Mulai menulis...'}
              </div>
            )}
          </>
        )}
      </main>
    </div>
  );
}
