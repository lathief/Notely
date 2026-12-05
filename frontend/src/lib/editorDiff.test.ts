import { describe, expect, it } from 'vitest';
import { diffChange } from './editorDiff';

function apply(current: string, change: { from: number; to: number; insert: string }) {
  return current.slice(0, change.from) + change.insert + current.slice(change.to);
}

describe('diffChange', () => {
  it('null bila sama', () => {
    expect(diffChange('abc', 'abc')).toBeNull();
  });

  it('menghasilkan perubahan minimal di tengah teks', () => {
    expect(diffChange('halo dunia', 'halo, dunia')).toEqual({ from: 4, to: 4, insert: ',' });
    expect(diffChange('halo dunia', 'halo')).toEqual({ from: 4, to: 10, insert: '' });
    expect(diffChange('', 'baru')).toEqual({ from: 0, to: 0, insert: 'baru' });
  });

  it('hasil penerapan selalu sama dengan teks tujuan', () => {
    const cases: [string, string][] = [
      ['aaa', 'aa'],
      ['aaa', 'aaaa'],
      ['abcabc', 'abc'],
      ['x\ny\nz', 'x\nz'],
      ['', ''],
      ['kopi', 'tehkopi'],
    ];
    for (const [a, b] of cases) {
      const change = diffChange(a, b);
      expect(change ? apply(a, change) : a).toBe(b);
    }
  });

  it('surrogate rendah yang sama di akhir tidak dipisahkan dari pasangannya', () => {
    const a = '\uD83D\uDE00x';
    const b = '\uD83E\uDE00x';
    const change = diffChange(a, b)!;
    expect(apply(a, change)).toBe(b);
    expect(change.insert).toBe('\uD83E\uDE00');
  });

  it('tidak memotong surrogate pair', () => {
    const a = 'a😀b';
    const b = 'a😁b'; // 😀 = D83D DE00, 😁 = D83D DE01: awalan sama persis satu unit
    const change = diffChange(a, b)!;
    expect(apply(a, change)).toBe(b);
    expect(change.insert).toBe('😁');
    expect(change.from).toBe(1);
    expect(change.to).toBe(3);
  });
});
