import { describe, expect, it } from 'vitest';
import { EXTENSION_LANGUAGES } from './noteFormat';
import { hasLanguage, loadLanguage } from './editorLanguage';

describe('loadLanguage', () => {
  it('memuat semua bahasa yang terdaftar', async () => {
    const names = ['markdown', 'json', 'javascript', 'typescript', 'python', 'sql', 'css', 'html', 'xml', 'yaml', 'java', 'rust', 'go', 'shell', 'toml', 'ini'];
    for (const name of names) {
      expect(hasLanguage(name), name).toBe(true);
      expect(await loadLanguage(name), name).not.toBeNull();
    }
  });

  it('format tanpa bahasa (teks, csv) mengembalikan null', async () => {
    expect(await loadLanguage('text')).toBeNull();
    expect(await loadLanguage('csv')).toBeNull();
    expect(await loadLanguage('tidak-ada')).toBeNull();
  });

  it('setiap bahasa yang bisa dideteksi dari ekstensi punya pemuat atau memang polos', () => {
    const plain = new Set(['csv', 'tsv', 'text', 'config']);
    for (const language of EXTENSION_LANGUAGES) {
      expect(hasLanguage(language) || plain.has(language), language).toBe(true);
    }
  });
});
