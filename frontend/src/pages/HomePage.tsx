import { useCallback, useEffect, useMemo, useRef, useState } from 'react';
import { Link, useNavigate } from 'react-router-dom';
import { api } from '../api/client';
import DeviceSettingsModal from '../components/DeviceSettingsModal';
import NoteList from '../components/NoteList';
import ThemeToggle from '../components/ThemeToggle';
import { useDebounced } from '../hooks/useDebounced';
import { searchTerms } from '../lib/search';
import { normalizeTag } from '../lib/tags';
import { btnGhost, btnPrimary, inputField, pageBg } from '../lib/ui';
import type { DeviceNoteItem, TagCount } from '../types/device';

const PAGE_SIZE = 20;
const SEARCH_DEBOUNCE_MS = 300;

const errorMessage = (err: unknown) => (err instanceof Error ? err.message : 'Terjadi kesalahan');

export default function HomePage() {
  const navigate = useNavigate();
  const [items, setItems] = useState<DeviceNoteItem[]>([]);
  const [total, setTotal] = useState(0);
  const [tags, setTags] = useState<TagCount[]>([]);
  const [activeTag, setActiveTag] = useState<string | null>(null);
  const [query, setQuery] = useState('');
  const debouncedQuery = useDebounced(query, SEARCH_DEBOUNCE_MS);
  const terms = useMemo(() => searchTerms(debouncedQuery), [debouncedQuery]);
  // Query dikirim hanya bila punya istilah valid; selain itu daftar biasa
  const activeQuery = terms.length > 0 ? debouncedQuery.trim() : '';
  const typedButInvalid = query.trim() !== '' && searchTerms(query).length === 0;
  const [deviceOpen, setDeviceOpen] = useState(false);
  const [loading, setLoading] = useState(true);
  const [loadingMore, setLoadingMore] = useState(false);
  const [error, setError] = useState<string | null>(null);

  const loadTags = useCallback(async () => {
    try {
      setTags((await api.listTags()).tags);
    } catch {
      /* daftar tag hanya pelengkap filter; kegagalannya tidak menghalangi daftar catatan */
    }
  }, []);

  // Hanya respons permintaan terbaru yang dipakai, supaya hasil pencarian lama tidak menimpa yang baru
  const requestId = useRef(0);

  // Hanya pemuatan pertama: perangkat tanpa satu pun catatan langsung dibawa ke /new (alur satu klik tanpa akun).
  // Mengosongkan daftar sendiri sesudahnya tidak memicu ini.
  const firstLoad = useRef(true);

  const load = useCallback(async (tag: string | null, q: string) => {
    const id = ++requestId.current;
    setLoading(true);
    setError(null);
    try {
      const page = await api.listDeviceNotes({ limit: PAGE_SIZE, tag: tag ?? undefined, q: q || undefined });
      if (id !== requestId.current) return;
      if (firstLoad.current) {
        firstLoad.current = false;
        if (page.total === 0 && !tag && !q) {
          navigate('/new', { replace: true });
          return;
        }
      }
      setItems(page.items);
      setTotal(page.total);
    } catch (err) {
      if (id === requestId.current) setError(errorMessage(err));
    } finally {
      if (id === requestId.current) setLoading(false);
    }
  }, [navigate]);

  useEffect(() => {
    void load(activeTag, activeQuery);
  }, [load, activeTag, activeQuery]);

  useEffect(() => {
    void loadTags();
  }, [loadTags]);

  const loadMore = async () => {
    setLoadingMore(true);
    setError(null);
    try {
      const id = requestId.current;
      const page = await api.listDeviceNotes({
        limit: PAGE_SIZE,
        offset: items.length,
        tag: activeTag ?? undefined,
        q: activeQuery || undefined,
      });
      if (id !== requestId.current) return; // filter berubah selama menunggu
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
      void loadTags();
    } catch (err) {
      setError(errorMessage(err));
    }
  };

  const updateTags = (noteId: string, update: (tags: string[]) => string[]) =>
    setItems((prev) => prev.map((n) => (n.note_id === noteId ? { ...n, tags: update(n.tags) } : n)));

  /** Mengembalikan true bila tag berhasil ditambahkan (supaya kolom isian ditutup). */
  const addTag = async (item: DeviceNoteItem, raw: string): Promise<boolean> => {
    if (normalizeTag(raw) === null) {
      setError("Tag tidak valid: 1-32 karakter huruf, angka, '-' atau '_'");
      return false;
    }
    try {
      const { tag } = await api.addTag(item.note_id, raw);
      setError(null);
      updateTags(item.note_id, (t) => (t.includes(tag) ? t : [...t, tag].sort()));
      void loadTags();
      return true;
    } catch (err) {
      setError(errorMessage(err));
      return false;
    }
  };

  const removeTag = async (item: DeviceNoteItem, tag: string) => {
    try {
      await api.removeTag(item.note_id, tag);
      updateTags(item.note_id, (t) => t.filter((x) => x !== tag));
      if (activeTag === tag) {
        // catatan ini tidak lagi cocok dengan filter yang aktif
        setItems((prev) => prev.filter((n) => n.note_id !== item.note_id));
        setTotal((t) => Math.max(0, t - 1));
      }
      void loadTags();
    } catch (err) {
      setError(errorMessage(err));
    }
  };

  const filterByTag = (tag: string | null) => setActiveTag((current) => (current === tag ? null : tag));

  const chip = (label: string, active: boolean, onClick: () => void, key?: string) => (
    <button
      key={key ?? label}
      type="button"
      onClick={onClick}
      aria-pressed={active}
      className={`rounded-full px-3 py-1 text-xs font-medium ${
        active
          ? 'bg-slate-900 text-white dark:bg-slate-200 dark:text-slate-900'
          : 'bg-white text-slate-600 ring-1 ring-slate-200 hover:bg-slate-50 dark:bg-slate-900 dark:text-slate-300 dark:ring-slate-700 dark:hover:bg-slate-800'
      }`}
    >
      {label}
    </button>
  );

  return (
    <div className={`min-h-screen ${pageBg}`}>
      <header className="border-b border-slate-200 bg-white dark:border-slate-800 dark:bg-slate-900">
        <div className="mx-auto flex max-w-3xl items-center gap-3 px-4 py-3">
          <div className="flex h-9 w-9 items-center justify-center rounded-lg bg-slate-900 font-mono text-sm font-bold text-white dark:bg-slate-200 dark:text-slate-900">
            N
          </div>
          <h1 className="flex-1 text-lg font-semibold text-slate-900 dark:text-slate-100">Notely</h1>
          <button type="button" onClick={() => setDeviceOpen(true)} className={btnGhost}>
            Perangkat
          </button>
          <ThemeToggle />
          <Link to="/new" className={`px-4 py-1.5 text-xs ${btnPrimary}`}>
            Catatan baru
          </Link>
        </div>
      </header>

      <main className="mx-auto max-w-3xl px-4 py-6">
        <h2 className="mb-3 text-sm font-semibold text-slate-700 dark:text-slate-300">Catatan di perangkat ini</h2>

        <div className="relative mb-3">
          <input
            type="search"
            value={query}
            onChange={(e) => setQuery(e.target.value)}
            onKeyDown={(e) => e.key === 'Escape' && setQuery('')}
            aria-label="Cari catatan"
            placeholder="Cari judul atau isi catatan..."
            maxLength={200}
            className={`w-full px-3 py-2 text-sm ${inputField}`}
          />
          {typedButInvalid && (
            <p className="mt-1 text-xs text-slate-500 dark:text-slate-400">Ketik minimal 2 huruf atau angka.</p>
          )}
        </div>

        {tags.length > 0 && (
          <div role="group" aria-label="Filter tag" className="mb-4 flex flex-wrap gap-2">
            {chip('Semua', activeTag === null, () => setActiveTag(null))}
            {tags.map((t) => chip(`${t.tag} (${t.count})`, activeTag === t.tag, () => filterByTag(t.tag), t.tag))}
          </div>
        )}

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
              {activeQuery
                ? `Tidak ada catatan yang cocok dengan "${activeQuery}"${activeTag ? ` dan bertag "${activeTag}"` : ''}.`
                : activeTag
                  ? `Tidak ada catatan bertag "${activeTag}".`
                  : 'Belum ada catatan. Catatan yang Anda buat atau buka di perangkat ini akan muncul di sini.'}
            </p>
            {!activeTag && !activeQuery && (
              <Link to="/new" className={`mt-4 inline-block px-4 py-2 text-sm ${btnPrimary}`}>
                Buat catatan pertama
              </Link>
            )}
          </div>
        ) : (
          <>
            <NoteList
              items={items}
              terms={terms}
              onRemove={remove}
              onAddTag={addTag}
              onRemoveTag={removeTag}
              onFilterTag={filterByTag}
            />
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

      {deviceOpen && (
        <DeviceSettingsModal
          onClose={() => setDeviceOpen(false)}
          onChanged={() => {
            // ID baru = daftar, tag, dan filter lama tidak berlaku lagi
            setActiveTag(null);
            setQuery('');
            void load(null, '');
            void loadTags();
          }}
        />
      )}
    </div>
  );
}
