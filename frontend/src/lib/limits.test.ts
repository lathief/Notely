import { describe, expect, it } from 'vitest';
import { checkLimits, MAX_CONTENT_BYTES, MAX_TITLE_CHARS } from './limits';

describe('checkLimits', () => {
  it('menerima judul dan isi di dalam batas', () => {
    expect(checkLimits('x'.repeat(MAX_TITLE_CHARS), 'a'.repeat(MAX_CONTENT_BYTES))).toBeNull();
  });

  it('menolak isi lebih dari 1 MiB', () => {
    expect(checkLimits('t', 'a'.repeat(MAX_CONTENT_BYTES + 1))).toMatch(/1 MiB/);
  });

  it('menghitung isi dalam byte UTF-8, bukan karakter', () => {
    // 'é' = 2 byte: 524289 karakter = 1048578 byte
    expect(checkLimits('t', 'é'.repeat(MAX_CONTENT_BYTES / 2 + 1))).toMatch(/1 MiB/);
    expect(checkLimits('t', 'é'.repeat(MAX_CONTENT_BYTES / 2))).toBeNull();
  });

  it('menghitung judul per karakter, termasuk di luar BMP', () => {
    expect(checkLimits('😀'.repeat(MAX_TITLE_CHARS), '')).toBeNull();
    expect(checkLimits('😀'.repeat(MAX_TITLE_CHARS + 1), '')).toMatch(/255/);
  });
});
