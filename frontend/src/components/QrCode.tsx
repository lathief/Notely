import { useMemo } from 'react';
import qrcode from 'qrcode-generator';

const QUIET_ZONE = 4; // modul kosong di sekeliling kode, syarat pembaca QR

/** Matriks gelap/terang dari teks. Level koreksi "M": cukup untuk UUID dan tetap mudah dipindai. */
export function qrModules(text: string): boolean[][] {
  const qr = qrcode(0, 'M'); // 0 = ukuran otomatis
  qr.addData(text);
  qr.make();
  const n = qr.getModuleCount();
  return Array.from({ length: n }, (_, r) => Array.from({ length: n }, (_, c) => qr.isDark(r, c)));
}

/**
 * Kode QR sebagai SVG (tanpa innerHTML). Selalu hitam di atas putih, tidak mengikuti tema gelap,
 * karena pemindai butuh kontras tinggi.
 */
export default function QrCode({ value, size = 168, label }: { value: string; size?: number; label: string }) {
  const { path, dim } = useMemo(() => {
    const m = qrModules(value);
    let d = '';
    m.forEach((row, r) =>
      row.forEach((dark, c) => {
        if (dark) d += `M${c + QUIET_ZONE} ${r + QUIET_ZONE}h1v1h-1z`;
      }),
    );
    return { path: d, dim: m.length + QUIET_ZONE * 2 };
  }, [value]);

  return (
    <svg
      role="img"
      aria-label={label}
      width={size}
      height={size}
      viewBox={`0 0 ${dim} ${dim}`}
      shapeRendering="crispEdges"
      className="rounded-lg"
    >
      <rect width={dim} height={dim} fill="#ffffff" />
      <path d={path} fill="#000000" />
    </svg>
  );
}
