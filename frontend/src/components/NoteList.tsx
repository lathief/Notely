import { Link } from 'react-router-dom';
import { formatRelative } from '../lib/time';
import type { DeviceNoteItem } from '../types/device';

interface Props {
  items: DeviceNoteItem[];
  onRemove: (item: DeviceNoteItem) => void;
}

export function noteHref(item: DeviceNoteItem): string {
  return `${item.role === 'EDIT' ? '/e' : '/v'}/${item.slug}`;
}

export default function NoteList({ items, onRemove }: Props) {
  return (
    <ul className="divide-y divide-slate-200 overflow-hidden rounded-xl border border-slate-200 bg-white dark:divide-slate-800 dark:border-slate-800 dark:bg-slate-900">
      {items.map((item) => (
        <li key={item.note_id} className="group flex items-center gap-3 px-4 py-3">
          <Link to={noteHref(item)} className="min-w-0 flex-1">
            <div className="flex items-center gap-2">
              <span className="truncate font-medium text-slate-900 dark:text-slate-100">{item.title || 'Untitled Note'}</span>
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
        </li>
      ))}
    </ul>
  );
}
