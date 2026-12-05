import { useEffect, useState } from 'react';
import { api } from '../api/client';
import { getDeviceId, isValidDeviceId, normalizeDeviceId, setDeviceId } from '../lib/deviceId';
import { btnGhost, btnPrimary, inputField } from '../lib/ui';
import QrCode from './QrCode';

interface Props {
  onClose: () => void;
  /** Dipanggil setelah ID perangkat diganti, supaya daftar dimuat ulang. */
  onChanged: () => void;
}

const mask = (id: string) => `${id.slice(0, 4)}••••-••••-••••-••••-••••••••${id.slice(-4)}`;

export default function DeviceSettingsModal({ onClose, onChanged }: Props) {
  const [current, setCurrent] = useState(getDeviceId);
  const [revealed, setRevealed] = useState(false);
  const [copied, setCopied] = useState(false);
  const [code, setCode] = useState('');
  const [busy, setBusy] = useState(false);
  const [feedback, setFeedback] = useState<{ kind: 'ok' | 'error'; text: string } | null>(null);

  useEffect(() => {
    const onKey = (e: KeyboardEvent) => e.key === 'Escape' && onClose();
    window.addEventListener('keydown', onKey);
    return () => window.removeEventListener('keydown', onKey);
  }, [onClose]);

  const copy = async () => {
    try {
      await navigator.clipboard.writeText(current);
      setCopied(true);
      window.setTimeout(() => setCopied(false), 2000);
    } catch {
      // clipboard tidak tersedia di konteks non-secure: tampilkan agar bisa disalin manual
      setRevealed(true);
      setFeedback({ kind: 'error', text: 'Tidak bisa menyalin otomatis. Salin kode yang ditampilkan secara manual.' });
    }
  };

  const importCode = async (e: React.FormEvent) => {
    e.preventDefault();
    setFeedback(null);
    if (!isValidDeviceId(code)) {
      setFeedback({ kind: 'error', text: 'Kode tidak valid. Kode perangkat berbentuk xxxxxxxx-xxxx-xxxx-xxxx-xxxxxxxxxxxx.' });
      return;
    }
    const next = normalizeDeviceId(code);
    if (next === current) {
      setFeedback({ kind: 'error', text: 'Kode ini sudah dipakai di browser ini.' });
      return;
    }
    const ok = window.confirm(
      'Ganti kode perangkat?\n\nDaftar catatan di browser ini akan diganti dengan daftar milik kode baru. ' +
        'Catatan pada kode lama tidak dihapus, tetapi Anda perlu menyimpan kode lama untuk membukanya kembali.',
    );
    if (!ok) return;

    setBusy(true);
    try {
      setDeviceId(next);
      setCurrent(next);
      setCode('');
      setRevealed(false);
      onChanged();
      // Periksa kode baru supaya salah ketik (kode valid tapi milik siapa pun) langsung kelihatan
      const page = await api.listDeviceNotes({ limit: 1 });
      setFeedback(
        page.total > 0
          ? { kind: 'ok', text: `Terhubung. ${page.total} catatan ditemukan untuk kode ini.` }
          : { kind: 'error', text: 'Kode diterapkan, tetapi belum ada catatan untuk kode ini. Pastikan tidak ada salah ketik.' },
      );
    } catch (err) {
      setFeedback({ kind: 'error', text: err instanceof Error ? err.message : 'Gagal memeriksa kode baru.' });
    } finally {
      setBusy(false);
    }
  };

  return (
    <div
      className="fixed inset-0 z-50 flex items-center justify-center bg-slate-900/40 p-4"
      onClick={onClose}
      role="presentation"
    >
      <div
        className="w-full max-w-md rounded-2xl bg-white p-6 shadow-xl dark:bg-slate-900"
        onClick={(e) => e.stopPropagation()}
        role="dialog"
        aria-modal="true"
        aria-label="Kode perangkat"
      >
        <div className="mb-3 flex items-start justify-between">
          <h2 className="text-lg font-semibold text-slate-900 dark:text-slate-100">Kode perangkat</h2>
          <button onClick={onClose} aria-label="Tutup" className="rounded p-1 text-slate-400 hover:bg-slate-100 dark:hover:bg-slate-800">
            ×
          </button>
        </div>

        <p className="mb-3 rounded-lg bg-amber-50 px-3 py-2 text-xs text-amber-800 dark:bg-amber-950 dark:text-amber-200">
          Kode ini bukan akun dan bukan kata sandi. Siapa pun yang memilikinya bisa melihat daftar catatan perangkat ini,
          termasuk tautan edit. Jangan dibagikan ke orang lain.
        </p>

        <section aria-label="Kode saat ini" className="mb-5">
          <h3 className="mb-1 text-sm font-medium text-slate-700 dark:text-slate-300">Kode perangkat ini</h3>
          <div className="flex items-center gap-2 rounded-lg border border-slate-200 bg-slate-50 p-2 dark:border-slate-700 dark:bg-slate-800">
            <code data-testid="device-code" className="min-w-0 flex-1 break-all px-1 font-mono text-xs text-slate-700 dark:text-slate-200">
              {revealed ? current : mask(current)}
            </code>
            <button type="button" onClick={() => setRevealed((r) => !r)} className={btnGhost}>
              {revealed ? 'Sembunyikan' : 'Tampilkan'}
            </button>
            <button type="button" onClick={() => void copy()} className={btnGhost}>
              {copied ? 'Disalin' : 'Salin'}
            </button>
          </div>
          <p className="mt-1 text-xs text-slate-500 dark:text-slate-400">
            Simpan kode ini untuk membuka daftar yang sama di browser atau perangkat lain.
          </p>
          {revealed && (
            <div className="mt-3 flex items-start gap-3">
              <QrCode value={current} label="Kode QR dari kode perangkat" />
              <p className="text-xs text-slate-500 dark:text-slate-400">
                Pindai dengan kamera ponsel, salin teks yang muncul, lalu tempel di kolom "Pakai kode" pada perangkat
                tujuan. QR ini sama sensitifnya dengan kodenya: jangan ditampilkan di depan orang lain.
              </p>
            </div>
          )}
        </section>

        <form onSubmit={importCode} aria-label="Pakai kode dari perangkat lain" className="border-t border-slate-100 pt-4 dark:border-slate-800">
          <h3 className="mb-1 text-sm font-medium text-slate-700 dark:text-slate-300">Pakai kode dari perangkat lain</h3>
          <div className="flex gap-2">
            <input
              value={code}
              onChange={(e) => setCode(e.target.value)}
              aria-label="Kode perangkat lain"
              placeholder="xxxxxxxx-xxxx-xxxx-xxxx-xxxxxxxxxxxx"
              autoComplete="off"
              spellCheck={false}
              className={`min-w-0 flex-1 px-3 py-2 font-mono text-xs ${inputField}`}
            />
            <button type="submit" disabled={busy || code.trim() === ''} className={`px-3 py-2 text-xs ${btnPrimary}`}>
              {busy ? 'Memeriksa...' : 'Pakai kode'}
            </button>
          </div>
        </form>

        {feedback && (
          <p
            role={feedback.kind === 'error' ? 'alert' : 'status'}
            className={`mt-3 text-xs ${feedback.kind === 'error' ? 'text-rose-600 dark:text-rose-400' : 'text-emerald-700 dark:text-emerald-400'}`}
          >
            {feedback.text}
          </p>
        )}
      </div>
    </div>
  );
}
