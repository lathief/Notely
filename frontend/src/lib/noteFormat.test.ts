import { describe, expect, it } from 'vitest';
import { detectFormat, downloadFileName, previewableFormat } from './noteFormat';

describe('detectFormat', () => {
  it('memprioritaskan ekstensi judul', () => {
    expect(detectFormat('catatan.json', 'bukan json').id).toBe('json');
    expect(detectFormat('main.go', '').language).toBe('go');
    expect(detectFormat('data.TSV', '').id).toBe('csv');
  });

  it('mendeteksi dari isi bila judul tanpa ekstensi', () => {
    expect(detectFormat('x', '{"a":1}').id).toBe('json');
    expect(detectFormat('x', '# Judul\nisi').id).toBe('markdown');
    expect(detectFormat('x', 'a,b\n1,2\n3,4').id).toBe('csv');
    expect(detectFormat('x', 'teks biasa saja').id).toBe('text');
  });

  it('JSON rusak jatuh ke format lain', () => {
    expect(detectFormat('x', '{rusak').id).toBe('text');
  });
});

describe('previewableFormat', () => {
  it('.txt tidak punya pratinjau', () => {
    expect(previewableFormat(detectFormat('a.txt', ''))).toBe(false);
    expect(previewableFormat(detectFormat('a.md', ''))).toBe(true);
  });
});

describe('downloadFileName', () => {
  it('menambah ekstensi dan membersihkan karakter terlarang', () => {
    const md = detectFormat('x', '# a');
    expect(downloadFileName('Catatan Saya', md)).toBe('Catatan-Saya.md');
    expect(downloadFileName('a/b:c', md)).toBe('a-b-c.md');
    expect(downloadFileName('  ', md)).toBe('catatan.md');
    expect(downloadFileName('data.csv', md)).toBe('data.csv');
  });
});
