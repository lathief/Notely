import { useState } from 'react';
import { Link } from 'react-router-dom';
import { MAX_TAGS_PER_NOTE } from '../lib/tags';
import { formatRelative } from '../lib/time';
import { splitByTerms } from '../lib/search';
import { inputField } from '../lib/ui';
import type { DeviceNoteItem } from '../types/device';

interface Props {
  items: DeviceNoteItem[];
  onRemove: (item: DeviceNoteItem) => void;
  onAddTag: (item: DeviceNoteItem, tag: string) => Promise<boolean>;
  onRemoveTag: (item: DeviceNoteItem, tag: string) => void;
  onFilterTag: (tag: string) => void;
  /** Istilah pencarian aktif, untuk menandai kata yang cocok */
  terms?: string[];
}

function Highlight({ text, terms }: { text: string; terms: string[] }) {
  return (
    <>
      {splitByTerms(text, terms).map((part, i) =>
        part.match ? (
          <mark key={i} className="rounded bg-amber-200 px-0.5 text-slate-900 dark:bg-amber-500/40 dark:text-slate-100">
            {part.text}
          </mark>
        ) : (
          <span key={i}>{part.text}</span>
        ),
      )}
    </>
  );
}

export function noteHref(item: DeviceNoteItem): string {
  return `${item.role === 'EDIT' ? '/e' : '/v'}/${item.slug}`;
}

function AddTag({ onAdd }: { onAdd: (tag: string) => Promise<boolean> }) {
  const [open, setOpen] = useState(false);
  const [value, setValue] = useState('');

  if (!open) {
    return (
      <button
        type="button"
        onClick={() => setOpen(true)}
        className="rounded-full border border-dashed border-slate-300 px-2 py-0.5 text-[11px] text-slate-500 hover:bg-slate-50 dark:border-slate-600 dark:text-slate-400 dark:hover:bg-slate-800"
      >
        + Tag
      </button>
    );
  }
  return (
    <form
      className="inline-flex"
      onSubmit={async (e) => {
        e.preventDefault();
        if (await onAdd(value)) {
          setValue('');
          setOpen(false);
        }
      }}
    >
      <input
        autoFocus
        value={value}
        onChange={(e) => setValue(e.target.value)}
        onKeyDown={(e) => e.key === 'Escape' && setOpen(false)}
        onBlur={() => !value && setOpen(false)}
        aria-label="Nama tag"
        placeholder="nama tag"
        maxLength={40}
        className={`w-28 px-2 py-0.5 text-[11px] ${inputField}`}
      />
    </form>
  );
}

export default function NoteList({ items, onRemove, onAddTag, onRemoveTag, onFilterTag, terms = [] }: Props) {
  return (
    <ul className="divide-y divide-slate-200 overflow-hidden rounded-xl border border-slate-200 bg-white dark:divide-slate-800 dark:border-slate-800 dark:bg-slate-900">
      {items.map((item) => (
        <li key={item.note_id} className="px-4 py-3">
          <div className="flex items-center gap-3">
            <Link to={noteHref(item)} className="min-w-0 flex-1">
              <div className="flex items-center gap-2">
                <span className="truncate font-medium text-slate-900 dark:text-slate-100">
                  <Highlight text={item.title || 'Untitled Note'} terms={terms} />
                </span>
                {item.is_protected && (
                  <span title="Dilindungi password" className="shrink-0 text-xs text-amber-600 dark:text-amber-400">
                    Terkunci
                  </span>
                )}
              </div>
              <div className="mt-0.5 flex flex-wrap items-center gap-x-2 text-xs text-slate-500 dark:text-slate-400">
                <span
                  className={`rounded-full px-1.5 py-0.5 text-[10px] font-semibold uppercase ${
                    item.role === 'EDIT'
                      ? 'bg-emerald-100 text-emerald-700 dark:bg-emerald-950 dark:text-emerald-300'
                      : 'bg-slate-200 text-slate-600 dark:bg-slate-800 dark:text-slate-300'
                  }`}
                >
                  {item.role === 'EDIT' ? 'Edit' : 'Baca'}
                </span>
                <span>Diedit {formatRelative(item.last_edited_at)}</span>
                <span>Dibuka {formatRelative(item.last_opened_at)}</span>
                {item.expires_at && <span>Kedaluwarsa {formatRelative(item.expires_at)}</span>}
              </div>
              {item.snippet && (
                <p className="mt-1 line-clamp-2 break-words text-xs text-slate-600 dark:text-slate-400">
                  <Highlight text={item.snippet} terms={terms} />
                </p>
              )}
            </Link>
            <button
              type="button"
              onClick={() => onRemove(item)}
              aria-label={`Hapus ${item.title || 'catatan'} dari daftar`}
              title="Hapus dari daftar (catatannya tidak dihapus)"
              className="shrink-0 rounded-lg px-2 py-1 text-xs text-slate-500 hover:bg-slate-100 hover:text-rose-600 dark:text-slate-400 dark:hover:bg-slate-800 dark:hover:text-rose-400"
            >
              Lepas
            </button>
          </div>

          <div className="mt-2 flex flex-wrap items-center gap-1.5">
            {item.tags.map((tag) => (
              <span
                key={tag}
                className="inline-flex items-center overflow-hidden rounded-full bg-slate-100 text-[11px] text-slate-700 dark:bg-slate-800 dark:text-slate-300"
              >
                <button
                  type="button"
                  onClick={() => onFilterTag(tag)}
                  title={`Tampilkan catatan bertag ${tag}`}
                  className="px-2 py-0.5 hover:bg-slate-200 dark:hover:bg-slate-700"
                >
                  {tag}
                </button>
                <button
                  type="button"
                  onClick={() => onRemoveTag(item, tag)}
                  aria-label={`Hapus tag ${tag}`}
                  className="px-1.5 py-0.5 text-slate-400 hover:bg-slate-200 hover:text-rose-600 dark:hover:bg-slate-700 dark:hover:text-rose-400"
                >
                  ×
                </button>
              </span>
            ))}
            {item.tags.length < MAX_TAGS_PER_NOTE && <AddTag onAdd={(tag) => onAddTag(item, tag)} />}
          </div>
        </li>
      ))}
    </ul>
  );
}
