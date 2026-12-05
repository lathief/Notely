// @vitest-environment jsdom
import { cleanup, render, screen } from '@testing-library/react';
import { afterEach, describe, expect, it } from 'vitest';
import MarkdownView from './MarkdownView';

afterEach(cleanup);

describe('MarkdownView daftar centang', () => {
  it('menampilkan kotak centang tidak aktif sesuai status', () => {
    render(<MarkdownView content={'- [ ] belum\n- [x] selesai\n- biasa'} />);
    const boxes = screen.getAllByRole('checkbox') as HTMLInputElement[];
    expect(boxes).toHaveLength(2);
    expect(boxes.map((b) => b.checked)).toEqual([false, true]);
    expect(boxes.every((b) => b.disabled)).toBe(true);
    expect(screen.getByText('biasa')).toBeTruthy();
  });

  it('daftar bernomor tidak diperlakukan sebagai centang', () => {
    render(<MarkdownView content={'1. [ ] teks'} />);
    expect(screen.queryByRole('checkbox')).toBeNull();
  });
});
