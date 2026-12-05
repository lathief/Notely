import { describe, expect, it } from 'vitest';
import { formatRelative } from './time';

const NOW = Date.parse('2026-03-10T12:00:00Z');
const ago = (seconds: number) => new Date(NOW - seconds * 1000).toISOString();

describe('formatRelative', () => {
  it('baru saja untuk kurang dari 45 detik', () => {
    expect(formatRelative(ago(10), NOW)).toBe('baru saja');
    expect(formatRelative(ago(-10), NOW)).toBe('baru saja');
  });

  it('menit, jam, dan hari yang lalu', () => {
    expect(formatRelative(ago(5 * 60), NOW)).toBe('5 menit yang lalu');
    expect(formatRelative(ago(3 * 3600), NOW)).toBe('3 jam yang lalu');
    expect(formatRelative(ago(3 * 86_400), NOW)).toBe('3 hari yang lalu');
    expect(formatRelative(ago(86_400), NOW)).toBe('kemarin');
    expect(formatRelative(ago(2 * 86_400), NOW)).toBe('kemarin dulu');
  });

  it('lebih dari 30 hari menjadi tanggal', () => {
    expect(formatRelative(ago(40 * 86_400), NOW)).toMatch(/2026/);
  });

  it('tanggal tidak valid menghasilkan string kosong', () => {
    expect(formatRelative('bukan tanggal', NOW)).toBe('');
  });
});
