import { useState } from 'react';
import { api } from '../api/client';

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
        className="w-full max-w-md rounded-2xl bg-white p-6 shadow-xl"
        onClick={(e) => e.stopPropagation()}
        role="dialog"
        aria-modal="true"
        aria-label="Bagikan catatan"
      >
        <div className="mb-4 flex items-start justify-between">
          <div>
            <h2 className="text-lg font-semibold text-slate-900">Bagikan catatan</h2>
            <p className="text-xs text-slate-500">Siapa pun dengan tautan bisa membuka catatan ini.</p>
          </div>
          <button onClick={onClose} aria-label="Tutup" className="rounded p-1 text-slate-400 hover:bg-slate-100">
            ×
          </button>
        </div>

        <div className="mb-3 flex rounded-lg bg-slate-100 p-1 text-sm">
          <button
            onClick={() => setTab('edit')}
            className={`flex-1 rounded-md py-1.5 font-medium ${tab === 'edit' ? 'bg-white shadow-sm text-slate-900' : 'text-slate-600'}`}
          >
            Bisa edit
          </button>
          <button
            onClick={() => setTab('view')}
            className={`flex-1 rounded-md py-1.5 font-medium ${tab === 'view' ? 'bg-white shadow-sm text-slate-900' : 'text-slate-600'}`}
          >
            Hanya baca
          </button>
        </div>

        <div className="mb-5 flex items-center gap-2 rounded-lg border border-slate-200 bg-slate-50 p-2">
          <input readOnly value={url} className="min-w-0 flex-1 bg-transparent px-1 font-mono text-xs text-slate-600" />
          <button
            onClick={copy}
            className="shrink-0 rounded-md bg-slate-900 px-3 py-1.5 text-xs font-semibold text-white hover:bg-slate-700"
          >
            {copied ? 'Disalin' : 'Salin'}
          </button>
        </div>

        <div className="space-y-4 border-t border-slate-100 pt-4 text-sm">
          <label className="flex items-center justify-between">
            <span className="font-medium text-slate-700">Lindungi dengan password</span>
            <input
              type="checkbox"
              checked={passwordEnabled}
              onChange={(e) => setPasswordEnabled(e.target.checked)}
              className="h-4 w-4 accent-slate-900"
            />
          </label>
          {passwordEnabled && (
            <input
              type="password"
              value={password}
              onChange={(e) => setPassword(e.target.value)}
              placeholder={isProtected ? 'Password baru (kosongkan untuk tetap)' : 'Password'}
              className="w-full rounded-lg border border-slate-200 px-3 py-2 text-sm focus:border-slate-400 focus:outline-none"
            />
          )}

          <label className="flex items-center justify-between gap-3">
            <span className="font-medium text-slate-700">Kedaluwarsa</span>
            <select
              value={ttlHours}
              onChange={(e) => setTtlHours(Number(e.target.value))}
              className="rounded-lg border border-slate-200 bg-white px-2 py-1.5 text-sm"
            >
              {TTL_OPTIONS.map((opt) => (
                <option key={opt.value} value={opt.value}>
                  {opt.label}
                </option>
              ))}
            </select>
          </label>

          <div className="flex items-center justify-between">
            {feedback && <p className="text-xs text-slate-500">{feedback}</p>}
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
