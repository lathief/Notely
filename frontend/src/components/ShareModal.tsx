import { useState } from 'react';
import { api } from '../api/client';
import { btnPrimary, inputField } from '../lib/ui';

interface Props {
  editSlug: string;
  viewSlug: string;
  isProtected: boolean;
  onClose: () => void;
  onSettingsSaved?: (isProtected: boolean) => void;
}

type Tab = 'edit' | 'view';

const TTL_OPTIONS = [
  { label: 'Tidak kedaluwarsa', value: 0 },
  { label: '1 jam', value: 1 },
  { label: '24 jam', value: 24 },
  { label: '7 hari', value: 168 },
  { label: '30 hari', value: 720 },
];

const tabClass = (active: boolean) =>
  `flex-1 rounded-md py-1.5 font-medium ${
    active
      ? 'bg-white text-slate-900 shadow-sm dark:bg-slate-700 dark:text-slate-100'
      : 'text-slate-600 dark:text-slate-400'
  }`;

export default function ShareModal({ editSlug, viewSlug, isProtected, onClose, onSettingsSaved }: Props) {
  const [tab, setTab] = useState<Tab>('edit');
  const [passwordEnabled, setPasswordEnabled] = useState(isProtected);
  const [password, setPassword] = useState('');
  const [ttlHours, setTtlHours] = useState(0);
  const [saving, setSaving] = useState(false);
  const [feedback, setFeedback] = useState<string | null>(null);
  const [copied, setCopied] = useState(false);

  const url = `${window.location.origin}/${tab === 'edit' ? 'e' : 'v'}/${tab === 'edit' ? editSlug : viewSlug}`;

  const copy = async () => {
    try {
      await navigator.clipboard.writeText(url);
      setCopied(true);
      window.setTimeout(() => setCopied(false), 2000);
    } catch {
      setFeedback('Salin manual: ' + url);
    }
  };

  const save = async () => {
    if (passwordEnabled && !isProtected && !password) {
      setFeedback('Masukkan password terlebih dahulu.');
      return;
    }
    if (passwordEnabled && password) {
      const byteLen = new TextEncoder().encode(password).length;
      if (byteLen < 8 || byteLen > 72) {
        setFeedback('Password harus 8 hingga 72 byte.');
        return;
      }
    }
    setSaving(true);
    setFeedback(null);
    try {
      // Password kosong pada catatan yang sudah berpassword = tetap (field tidak dikirim)
      const keepPassword = passwordEnabled && isProtected && !password;
      await api.updateSettings(editSlug, {
        ...(keepPassword ? {} : { password: passwordEnabled ? password : '' }),
        ttl_hours: ttlHours,
      });
      onSettingsSaved?.(passwordEnabled);
      setFeedback('Pengaturan tersimpan.');
      setPassword('');
    } catch (err) {
      setFeedback(err instanceof Error ? err.message : 'Gagal menyimpan.');
    } finally {
      setSaving(false);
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
        aria-label="Bagikan catatan"
      >
        <div className="mb-4 flex items-start justify-between">
          <div>
            <h2 className="text-lg font-semibold text-slate-900 dark:text-slate-100">Bagikan catatan</h2>
            <p className="text-xs text-slate-500 dark:text-slate-400">Siapa pun dengan tautan bisa membuka catatan ini.</p>
          </div>
          <button
            onClick={onClose}
            aria-label="Tutup"
            className="rounded p-1 text-slate-400 hover:bg-slate-100 dark:hover:bg-slate-800"
          >
            ×
          </button>
        </div>

        <div className="mb-3 flex rounded-lg bg-slate-100 p-1 text-sm dark:bg-slate-800">
          <button onClick={() => setTab('edit')} className={tabClass(tab === 'edit')}>
            Bisa edit
          </button>
          <button onClick={() => setTab('view')} className={tabClass(tab === 'view')}>
            Hanya baca
          </button>
        </div>

        <div className="mb-5 flex items-center gap-2 rounded-lg border border-slate-200 bg-slate-50 p-2 dark:border-slate-700 dark:bg-slate-800">
          <input
            readOnly
            value={url}
            className="min-w-0 flex-1 bg-transparent px-1 font-mono text-xs text-slate-600 dark:text-slate-300"
          />
          <button onClick={copy} className={`shrink-0 px-3 py-1.5 text-xs ${btnPrimary}`}>
            {copied ? 'Disalin' : 'Salin'}
          </button>
        </div>

        <div className="space-y-4 border-t border-slate-100 pt-4 text-sm dark:border-slate-800">
          <label className="flex items-center justify-between">
            <span className="font-medium text-slate-700 dark:text-slate-300">Lindungi dengan password</span>
            <input
              type="checkbox"
              checked={passwordEnabled}
              onChange={(e) => setPasswordEnabled(e.target.checked)}
              className="h-4 w-4 accent-slate-900 dark:accent-slate-300"
            />
          </label>
          {passwordEnabled && (
            <input
              type="password"
              value={password}
              onChange={(e) => setPassword(e.target.value)}
              placeholder={isProtected ? 'Password baru (kosongkan untuk tetap)' : 'Password'}
              className={`w-full px-3 py-2 text-sm ${inputField}`}
            />
          )}

          <label className="flex items-center justify-between gap-3">
            <span className="font-medium text-slate-700 dark:text-slate-300">Kedaluwarsa</span>
            <select
              value={ttlHours}
              onChange={(e) => setTtlHours(Number(e.target.value))}
              className={`px-2 py-1.5 text-sm ${inputField}`}
            >
              {TTL_OPTIONS.map((opt) => (
                <option key={opt.value} value={opt.value}>
                  {opt.label}
                </option>
              ))}
            </select>
          </label>

          <div className="flex items-center justify-between">
            {feedback && <p className="text-xs text-slate-500 dark:text-slate-400">{feedback}</p>}
            <button
              onClick={save}
              disabled={saving}
              className="ml-auto rounded-lg bg-emerald-700 px-4 py-2 text-xs font-semibold text-white hover:bg-emerald-600 disabled:opacity-50"
            >
              {saving ? 'Menyimpan...' : 'Simpan pengaturan'}
            </button>
          </div>
        </div>
      </div>
    </div>
  );
}
