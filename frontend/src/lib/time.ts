const rtf = new Intl.RelativeTimeFormat('id', { numeric: 'auto' });

/** Waktu relatif dalam bahasa Indonesia ("5 menit yang lalu"). Lebih dari 30 hari ditampilkan sebagai tanggal. */
export function formatRelative(iso: string, now: number = Date.now()): string {
  const time = new Date(iso).getTime();
  if (Number.isNaN(time)) return '';
  const diff = Math.round((time - now) / 1000); // negatif = lampau
  const abs = Math.abs(diff);
  if (abs < 45) return 'baru saja';
  if (abs < 3600) return rtf.format(Math.round(diff / 60), 'minute');
  if (abs < 86_400) return rtf.format(Math.round(diff / 3600), 'hour');
  if (abs < 30 * 86_400) return rtf.format(Math.round(diff / 86_400), 'day');
  return new Date(time).toLocaleDateString('id-ID', { day: 'numeric', month: 'short', year: 'numeric' });
}
