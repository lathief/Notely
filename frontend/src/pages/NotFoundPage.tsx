import { Link } from 'react-router-dom';
import ThemeToggle from '../components/ThemeToggle';
import { btnPrimary, pageBg } from '../lib/ui';

export default function NotFoundPage({ message }: { message: string }) {
  return (
    <div className={`flex min-h-screen flex-col items-center justify-center p-6 text-center ${pageBg}`}>
      <ThemeToggle className="fixed right-4 top-4" />
      <div className="flex h-14 w-14 items-center justify-center rounded-2xl bg-slate-200 font-mono text-2xl font-bold text-slate-700 dark:bg-slate-800 dark:text-slate-300">
        404
      </div>
      <h1 className="mt-4 text-lg font-semibold text-slate-900 dark:text-slate-100">{message}</h1>
      <p className="mt-1 text-sm text-slate-600 dark:text-slate-400">Tautan mungkin salah, atau catatan sudah dihapus.</p>
      <Link to="/new" className={`mt-5 px-4 py-2 text-sm ${btnPrimary}`}>
        Buat catatan baru
      </Link>
    </div>
  );
}
