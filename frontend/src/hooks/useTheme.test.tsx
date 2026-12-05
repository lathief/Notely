// @vitest-environment jsdom
import { act, cleanup, render, renderHook, screen } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';

type Listener = () => void;

function stubMatchMedia(dark: boolean) {
  const listeners = new Set<Listener>();
  const mql = {
    matches: dark,
    addEventListener: (_: string, l: Listener) => listeners.add(l),
    removeEventListener: (_: string, l: Listener) => listeners.delete(l),
  };
  Object.defineProperty(window, 'matchMedia', { configurable: true, value: () => mql });
  return {
    setOsDark(value: boolean) {
      mql.matches = value;
      listeners.forEach((l) => l());
    },
  };
}

// Store tema ada di tingkat modul, jadi setiap test memuat modul baru setelah matchMedia di-stub.
async function loadHook() {
  vi.resetModules();
  return import('./useTheme');
}

const isDarkClass = () => document.documentElement.classList.contains('dark');

beforeEach(() => {
  localStorage.clear();
  document.documentElement.classList.remove('dark');
});
afterEach(cleanup);

describe('useTheme', () => {
  it('tanpa pilihan tersimpan, mengikuti tema OS', async () => {
    stubMatchMedia(true);
    const { useTheme } = await loadHook();
    const { result } = renderHook(() => useTheme());
    expect(result.current.preference).toBe('system');
    expect(isDarkClass()).toBe(true);
  });

  it('pilihan eksplisit menimpa OS dan tersimpan di localStorage', async () => {
    stubMatchMedia(true);
    const { useTheme } = await loadHook();
    const { result } = renderHook(() => useTheme());

    act(() => result.current.setPreference('light'));
    expect(isDarkClass()).toBe(false);
    expect(localStorage.getItem('notely-theme')).toBe('light');

    act(() => result.current.setPreference('dark'));
    expect(isDarkClass()).toBe(true);
    expect(result.current.preference).toBe('dark');
  });

  it('memulihkan pilihan tersimpan saat dimuat', async () => {
    localStorage.setItem('notely-theme', 'dark');
    stubMatchMedia(false);
    const { useTheme } = await loadHook();
    const { result } = renderHook(() => useTheme());
    expect(result.current.preference).toBe('dark');
    expect(isDarkClass()).toBe(true);
  });

  it('mode system mengikuti perubahan tema OS, mode eksplisit tidak', async () => {
    const os = stubMatchMedia(false);
    const { useTheme } = await loadHook();
    const { result } = renderHook(() => useTheme());

    act(() => os.setOsDark(true));
    expect(isDarkClass()).toBe(true);

    act(() => result.current.setPreference('light'));
    act(() => os.setOsDark(true));
    expect(isDarkClass()).toBe(false);
  });
});

describe('ThemeToggle', () => {
  it('memutar pilihan tema saat diklik', async () => {
    stubMatchMedia(false);
    vi.resetModules();
    const { default: ThemeToggle } = await import('../components/ThemeToggle');
    render(<ThemeToggle />);

    const button = screen.getByRole('button');
    expect(button.textContent).toBe('Tema: Sistem');
    await userEvent.click(button);
    expect(button.textContent).toBe('Tema: Terang');
    await userEvent.click(button);
    expect(button.textContent).toBe('Tema: Gelap');
    expect(isDarkClass()).toBe(true);
    await userEvent.click(button);
    expect(button.textContent).toBe('Tema: Sistem');
  });
});
