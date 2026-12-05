import { describe, expect, it } from 'vitest';
import { MAX_TAG_CHARS, normalizeTag } from './tags';

describe('normalizeTag', () => {
  it('huruf kecil, tanpa #, spasi menjadi tanda hubung', () => {
    expect(normalizeTag('  Kerja ')).toBe('kerja');
    expect(normalizeTag('#Penting')).toBe('penting');
    expect(normalizeTag('Rapat   Mingguan')).toBe('rapat-mingguan');
    expect(normalizeTag('proyek_2026')).toBe('proyek_2026');
    expect(normalizeTag('日本語')).toBe('日本語');
  });

  it('menolak yang kosong, terlalu panjang, atau berkarakter terlarang', () => {
    for (const bad of ['', '   ', '#', 'a,b', 'a/b', '<script>', 'emoji😀', 'x'.repeat(MAX_TAG_CHARS + 1)]) {
      expect(normalizeTag(bad), JSON.stringify(bad)).toBeNull();
    }
  });

  it('batas dihitung per karakter, bukan byte', () => {
    expect(normalizeTag('é'.repeat(MAX_TAG_CHARS))).not.toBeNull();
  });
});
