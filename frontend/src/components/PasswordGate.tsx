import { useState } from 'react';
import { api } from '../api/client';
import { btnPrimary, inputField, pageBg } from '../lib/ui';
import type { Note } from '../types/note';
import ThemeToggle from './ThemeToggle';

interface Props {
  slug: string;
  onVerified: (note: Note, wsToken: string) => void;
}

export default function PasswordGate({ slug, onVerified }: Props) {
  const [password, setPassword] = useState('');
  const [error, setError] = useState<string | null>(null);
  const [loading, setLoading] = useState(false);

  const submit = async (e: React.FormEvent) => {
    e.preventDefault();
    setLoading(true);
    setError(null);
    try {
      const { note, ws_token } = await api.verifyPassword(slug, password);
      onVerified(note, ws_token);
    } catch (err) {
      setError(err instanceof Error ? err.message : 'Password salah');
    } finally {
      setLoading(false);
    }
  };

  return (
    <div className={`flex min-h-screen items-center justify-center p-4 ${pageBg}`}>
      <ThemeToggle className="fixed right-4 top-4" />
      <form onSubmit={submit} className="w-full max-w-sm rounded-2xl bg-white p-6 shadow-sm dark:bg-slate-900">
        <h1 className="mb-1 text-lg font-semibold text-slate-900 dark:text-slate-100">Catatan terkunci</h1>
        <p className="mb-4 text-xs text-slate-500 dark:text-slate-400">Masukkan password untuk membuka catatan ini.</p>
        <input
          type="password"
          value={password}
          onChange={(e) => setPassword(e.target.value)}
          autoFocus
          placeholder="Password"
          className={`mb-3 w-full px-3 py-2 text-sm ${inputField}`}
        />
        {error && <p className="mb-3 text-xs text-rose-600 dark:text-rose-400">{error}</p>}
        <button
          type="submit"
          disabled={loading || password.length === 0}
          className={`w-full py-2 text-sm ${btnPrimary}`}
        >
          {loading ? 'Memeriksa...' : 'Buka catatan'}
        </button>
      </form>
    </div>
  );
}
