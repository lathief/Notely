import { useEffect, useState } from 'react';
import { useNavigate } from 'react-router-dom';
import { api } from '../api/client';
import ThemeToggle from '../components/ThemeToggle';
import { btnPrimary, pageBg } from '../lib/ui';

/** Membuat catatan baru lalu langsung membukanya (alur satu klik tanpa akun). */
export default function NewNotePage() {
  const navigate = useNavigate();
  const [error, setError] = useState<string | null>(null);

  useEffect(() => {
    let cancelled = false;
    api
      .createNote()
      .then((note) => {
        if (cancelled) return;
        navigate(`/e/${note.edit_slug ?? note.view_slug}`, { replace: true });
      })
      .catch((err: unknown) => {
        if (!cancelled) setError(err instanceof Error ? err.message : 'Gagal membuat catatan');
      });
    return () => {
      cancelled = true;
    };
  }, [navigate]);

  return (
    <div className={`flex min-h-screen flex-col items-center justify-center p-6 ${pageBg}`}>
      <ThemeToggle className="fixed right-4 top-4" />
      <div className="flex h-14 w-14 items-center justify-center rounded-2xl bg-slate-900 font-mono text-2xl font-bold text-white dark:bg-slate-200 dark:text-slate-900">
        N
      </div>
      <h1 className="mt-4 text-xl font-semibold text-slate-900 dark:text-slate-100">Notely</h1>
      <p className="mt-1 text-sm text-slate-500 dark:text-slate-400">Menyiapkan catatan baru...</p>
      <div className="mt-4 h-1 w-40 overflow-hidden rounded-full bg-slate-200 dark:bg-slate-800">
        <div className="h-full w-1/2 animate-pulse rounded-full bg-slate-900 dark:bg-slate-300" />
      </div>
      {error && (
        <div className="mt-6 text-center">
          <p role="alert" className="text-sm text-rose-600 dark:text-rose-400">
            {error}
          </p>
          <button onClick={() => window.location.reload()} className={`mt-3 px-4 py-2 text-sm ${btnPrimary}`}>
            Coba lagi
          </button>
        </div>
      )}
    </div>
  );
}
