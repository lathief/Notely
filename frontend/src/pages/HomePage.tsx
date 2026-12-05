import { useCallback, useEffect, useState } from 'react';
import { Link } from 'react-router-dom';
import { api } from '../api/client';
import NoteList from '../components/NoteList';
import ThemeToggle from '../components/ThemeToggle';
import { btnPrimary, pageBg } from '../lib/ui';
import type { DeviceNoteItem } from '../types/device';

const PAGE_SIZE = 20;

const errorMessage = (err: unknown) => (err instanceof Error ? err.message : 'Terjadi kesalahan');

export default function HomePage() {
  const [items, setItems] = useState<DeviceNoteItem[]>([]);
  const [total, setTotal] = useState(0);
  const [loading, setLoading] = useState(true);
  const [loadingMore, setLoadingMore] = useState(false);
  const [error, setError] = useState<string | null>(null);

  const load = useCallback(async () => {
    setLoading(true);
    setError(null);
    try {
      const page = await api.listDeviceNotes({ limit: PAGE_SIZE });
      setItems(page.items);
      setTotal(page.total);
    } catch (err) {
      setError(errorMessage(err));
    } finally {
      setLoading(false);
    }
  }, []);

  useEffect(() => {
    void load();
  }, [load]);

  const loadMore = async () => {
    setLoadingMore(true);
    setError(null);
    try {
      const page = await api.listDeviceNotes({ limit: PAGE_SIZE, offset: items.length });
      setItems((prev) => [...prev, ...page.items.filter((n) => !prev.some((p) => p.note_id === n.note_id))]);
      setTotal(page.total);
    } catch (err) {
      setError(errorMessage(err));
    } finally {
      setLoadingMore(false);
    }
  };

  const remove = async (item: DeviceNoteItem) => {
    const ok = window.confirm(
      `Lepas "${item.title || 'Untitled Note'}" dari daftar?\n\nCatatannya tidak dihapus, tetapi Anda perlu tautannya untuk membukanya lagi.`,
    );
    if (!ok) return;
    try {
      await api.removeDeviceNote(item.note_id);
      setItems((prev) => prev.filter((n) => n.note_id !== item.note_id));
      setTotal((t) => Math.max(0, t - 1));
    } catch (err) {
      setError(errorMessage(err));
    }
  };

  return (
    <div className={`min-h-screen ${pageBg}`}>
      <header className="border-b border-slate-200 bg-white dark:border-slate-800 dark:bg-slate-900">
        <div className="mx-auto flex max-w-3xl items-center gap-3 px-4 py-3">
          <div className="flex h-9 w-9 items-center justify-center rounded-lg bg-slate-900 font-mono text-sm font-bold text-white dark:bg-slate-200 dark:text-slate-900">
            N
          </div>
          <h1 className="flex-1 text-lg font-semibold text-slate-900 dark:text-slate-100">Notely</h1>
          <ThemeToggle />
          <Link to="/new" className={`px-4 py-1.5 text-xs ${btnPrimary}`}>
            Catatan baru
          </Link>
        </div>
      </header>

      <main className="mx-auto max-w-3xl px-4 py-6">
        <h2 className="mb-3 text-sm font-semibold text-slate-700 dark:text-slate-300">Catatan di perangkat ini</h2>

        {error && (
          <p role="alert" className="mb-3 rounded-lg bg-rose-50 px-3 py-2 text-xs text-rose-700 dark:bg-rose-950 dark:text-rose-300">
            {error}
          </p>
        )}

        {loading ? (
          <p className="text-sm text-slate-500 dark:text-slate-400">Memuat daftar...</p>
        ) : items.length === 0 ? (
          <div className="rounded-xl border border-dashed border-slate-300 p-8 text-center dark:border-slate-700">
            <p className="text-sm text-slate-600 dark:text-slate-400">
              Belum ada catatan. Catatan yang Anda buat atau buka di perangkat ini akan muncul di sini.
            </p>
            <Link to="/new" className={`mt-4 inline-block px-4 py-2 text-sm ${btnPrimary}`}>
              Buat catatan pertama
            </Link>
          </div>
        ) : (
          <>
            <NoteList items={items} onRemove={remove} />
            {items.length < total && (
              <button
                type="button"
                onClick={() => void loadMore()}
                disabled={loadingMore}
                className="mt-3 w-full rounded-lg border border-slate-200 py-2 text-xs font-medium text-slate-600 hover:bg-slate-50 disabled:opacity-50 dark:border-slate-700 dark:text-slate-300 dark:hover:bg-slate-800"
              >
                {loadingMore ? 'Memuat...' : `Muat lebih banyak (${total - items.length} lagi)`}
              </button>
            )}
          </>
        )}
      </main>
    </div>
  );
}
