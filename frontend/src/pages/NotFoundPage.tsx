import { Link } from 'react-router-dom';

export default function NotFoundPage({ message }: { message: string }) {
  return (
    <div className="flex min-h-screen flex-col items-center justify-center bg-slate-100 p-6 text-center">
      <div className="flex h-14 w-14 items-center justify-center rounded-2xl bg-slate-200 font-mono text-2xl font-bold text-slate-700">
        404
      </div>
      <h1 className="mt-4 text-lg font-semibold text-slate-900">{message}</h1>
      <p className="mt-1 text-sm text-slate-600">Tautan mungkin salah, atau catatan sudah dihapus.</p>
      <Link
        to="/"
        className="mt-5 rounded-lg bg-slate-900 px-4 py-2 text-sm font-semibold text-white hover:bg-slate-700"
      >
        Buat catatan baru
      </Link>
    </div>
  );
}
