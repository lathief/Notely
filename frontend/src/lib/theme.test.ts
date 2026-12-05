import { describe, expect, it } from 'vitest';
import { isDark, nextPreference, parsePreference } from './theme';

describe('theme', () => {
  it('parsePreference: nilai tak dikenal jatuh ke system', () => {
    expect(parsePreference('dark')).toBe('dark');
    expect(parsePreference('light')).toBe('light');
    expect(parsePreference('system')).toBe('system');
    expect(parsePreference(null)).toBe('system');
    expect(parsePreference('<script>')).toBe('system');
  });

  it('isDark: system mengikuti OS, pilihan eksplisit mengabaikan OS', () => {
    expect(isDark('system', true)).toBe(true);
    expect(isDark('system', false)).toBe(false);
    expect(isDark('dark', false)).toBe(true);
    expect(isDark('light', true)).toBe(false);
  });

  it('nextPreference memutar Sistem → Terang → Gelap → Sistem', () => {
    expect(nextPreference('system')).toBe('light');
    expect(nextPreference('light')).toBe('dark');
    expect(nextPreference('dark')).toBe('system');
  });
});
