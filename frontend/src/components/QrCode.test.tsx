// @vitest-environment jsdom
import { cleanup, render, screen } from '@testing-library/react';
import jsQR from 'jsqr';
import { afterEach, describe, expect, it } from 'vitest';
import QrCode, { qrModules } from './QrCode';

afterEach(cleanup);

const UUID = '123e4567-e89b-42d3-a456-426614174000';

describe('qrModules', () => {
  it('menghasilkan matriks persegi dengan pola penanda posisi di tiga sudut', () => {
    const m = qrModules(UUID);
    const n = m.length;
    expect(n).toBeGreaterThanOrEqual(21);
    expect(m.every((row) => row.length === n)).toBe(true);

    // pola penanda posisi 7x7: bingkai gelap, lingkaran terang, inti gelap 3x3
    for (const [r0, c0] of [
      [0, 0],
      [0, n - 7],
      [n - 7, 0],
    ]) {
      for (let i = 0; i < 7; i++) {
        expect(m[r0][c0 + i], `atas ${r0},${c0}+${i}`).toBe(true);
        expect(m[r0 + 6][c0 + i], `bawah ${r0},${c0}+${i}`).toBe(true);
        expect(m[r0 + i][c0]).toBe(true);
        expect(m[r0 + i][c0 + 6]).toBe(true);
      }
      expect(m[r0 + 1][c0 + 1]).toBe(false);
      expect(m[r0 + 3][c0 + 3]).toBe(true);
    }
  });

  it('deterministik: teks sama = matriks sama, teks beda = matriks beda', () => {
    expect(qrModules(UUID)).toEqual(qrModules(UUID));
    expect(qrModules(UUID)).not.toEqual(qrModules('aaaaaaaa-bbbb-4ccc-8ddd-eeeeeeeeeeee'));
  });
});

describe('keterbacaan QR', () => {
  // Menggambar matriks (dengan zona hening 4 modul seperti di SVG) ke piksel dan mendekodenya dengan pemindai nyata.
  function decode(text: string, scale = 6): string | null {
    const m = qrModules(text);
    const dim = (m.length + 8) * scale;
    const data = new Uint8ClampedArray(dim * dim * 4).fill(255);
    m.forEach((row, r) =>
      row.forEach((dark, c) => {
        if (!dark) return;
        for (let y = 0; y < scale; y++) {
          for (let x = 0; x < scale; x++) {
            const i = (((r + 4) * scale + y) * dim + (c + 4) * scale + x) * 4;
            data[i] = data[i + 1] = data[i + 2] = 0;
          }
        }
      }),
    );
    return jsQR(data, dim, dim)?.data ?? null;
  }

  it('kode perangkat dapat dipindai dan menghasilkan teks yang sama', () => {
    expect(decode(UUID)).toBe(UUID);
    expect(decode('aaaaaaaa-bbbb-4ccc-8ddd-eeeeeeeeeeee')).toBe('aaaaaaaa-bbbb-4ccc-8ddd-eeeeeeeeeeee');
  });

  it('kontrol negatif: QR yang dirusak melebihi koreksi kesalahan tidak terbaca (tes memang bisa gagal)', () => {
    const m = qrModules(UUID);
    const n = m.length;
    // balik sepertiga tengah semua modul (di luar penanda posisi sudut): jauh di atas ~15% koreksi level M
    const broken = m.map((row, r) => row.map((dark, c) => (r >= n / 3 && r < (2 * n) / 3 && c > 8 && c < n - 8 ? !dark : dark)));
    const scale = 6;
    const dim = (n + 8) * scale;
    const data = new Uint8ClampedArray(dim * dim * 4).fill(255);
    broken.forEach((row, r) =>
      row.forEach((dark, c) => {
        if (!dark) return;
        for (let y = 0; y < scale; y++) {
          for (let x = 0; x < scale; x++) {
            const i = (((r + 4) * scale + y) * dim + (c + 4) * scale + x) * 4;
            data[i] = data[i + 1] = data[i + 2] = 0;
          }
        }
      }),
    );
    expect(jsQR(data, dim, dim)?.data ?? null).not.toBe(UUID);
  });
});

describe('QrCode', () => {
  it('menggambar SVG berlabel dengan latar putih dan zona hening', () => {
    const { container } = render(<QrCode value={UUID} label="QR kode perangkat" />);
    const svg = screen.getByRole('img', { name: 'QR kode perangkat' });
    const n = qrModules(UUID).length;
    expect(svg.getAttribute('viewBox')).toBe(`0 0 ${n + 8} ${n + 8}`); // zona hening 4 modul di tiap sisi
    expect(container.querySelector('rect')?.getAttribute('fill')).toBe('#ffffff');
    expect(container.querySelector('path')?.getAttribute('fill')).toBe('#000000');
    // modul gelap pertama (0,0) ada di (4,4) setelah zona hening
    expect(container.querySelector('path')?.getAttribute('d')?.startsWith('M4 4h1v1h-1z')).toBe(true);
  });

  it('tidak memakai innerHTML: isi SVG hanya rect dan path', () => {
    const { container } = render(<QrCode value={UUID} label="x" />);
    expect([...container.querySelector('svg')!.children].map((e) => e.tagName.toLowerCase())).toEqual(['rect', 'path']);
  });
});
