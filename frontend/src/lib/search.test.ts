import { describe, expect, it } from 'vitest';
import { searchTerms, splitByTerms } from './search';

describe('searchTerms', () => {
  it('memecah di tanda baca dan membuang istilah 1 karakter', () => {
    expect(searchTerms('  Rapat   mingguan ')).toEqual(['Rapat', 'mingguan']);
    expect(searchTerms('c++ dan go')).toEqual(['dan', 'go']);
    expect(searchTerms('snake_case-kata')).toEqual(['snake', 'case', 'kata']);
    expect(searchTerms('日本語 テスト')).toEqual(['日本語', 'テスト']);
  });

  it('operator pencarian menjadi pemisah', () => {
    expect(searchTerms('+rapat -"tim" (x)*')).toEqual(['rapat', 'tim']);
  });

  it('kosong bila belum ada istilah yang valid', () => {
    for (const q of ['', '  ', 'a', 'a b c', '+-"%_']) expect(searchTerms(q), q).toEqual([]);
  });

  it('maksimum 5 istilah', () => {
    expect(searchTerms('satu dua tiga empat lima enam tujuh')).toHaveLength(5);
  });
});

describe('splitByTerms', () => {
  it('menandai bagian yang cocok tanpa membedakan huruf besar/kecil dan mempertahankan teks asli', () => {
    expect(splitByTerms('Rapat evaluasi RAPAT', ['rapat'])).toEqual([
      { text: 'Rapat', match: true },
      { text: ' evaluasi ', match: false },
      { text: 'RAPAT', match: true },
    ]);
  });

  it('tanpa istilah atau teks kosong mengembalikan satu bagian', () => {
    expect(splitByTerms('abc', [])).toEqual([{ text: 'abc', match: false }]);
    expect(splitByTerms('', ['abc'])).toEqual([{ text: '', match: false }]);
  });

  it('karakter khusus regex pada istilah tidak merusak pencocokan', () => {
    expect(splitByTerms('a.b c', ['a.b'])).toEqual([
      { text: 'a.b', match: true },
      { text: ' c', match: false },
    ]);
    expect(() => splitByTerms('x', ['(', '[', '\\'])).not.toThrow();
  });

  it('menggabungkan semua bagian kembali ke teks semula', () => {
    const text = 'Kinerja tim, kinerja bulanan: KINERJA!';
    expect(splitByTerms(text, ['kinerja']).map((p) => p.text).join('')).toBe(text);
  });
});
