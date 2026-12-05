import { useSyncExternalStore } from 'react';
import { isDark, parsePreference, THEME_KEY, type ThemePreference } from '../lib/theme';

// Store tingkat modul agar semua tombol tema (dan class di <html>) selalu sinkron.
const listeners = new Set<() => void>();
const media = typeof window !== 'undefined' && window.matchMedia ? window.matchMedia('(prefers-color-scheme: dark)') : null;

function readStored(): ThemePreference {
  try {
    return parsePreference(localStorage.getItem(THEME_KEY));
  } catch {
    return 'system'; // storage diblokir (mode privat tertentu)
  }
}

let current = readStored();

function apply() {
  document.documentElement.classList.toggle('dark', isDark(current, media?.matches ?? false));
}

apply();
// Saat preferensi "Sistem", ikuti perubahan tema OS secara langsung.
media?.addEventListener('change', () => {
  apply();
  listeners.forEach((l) => l());
});

export function setThemePreference(next: ThemePreference) {
  current = next;
  try {
    localStorage.setItem(THEME_KEY, next);
  } catch {
    /* tetap berlaku untuk sesi ini */
  }
  apply();
  listeners.forEach((l) => l());
}

function subscribe(listener: () => void) {
  listeners.add(listener);
  return () => listeners.delete(listener);
}

/** Tema yang sedang berlaku (sudah memperhitungkan mode Sistem). */
export function useIsDark(): boolean {
  return useSyncExternalStore(subscribe, () => document.documentElement.classList.contains('dark'));
}

export function useTheme() {
  const preference = useSyncExternalStore(subscribe, () => current);
  return { preference, setPreference: setThemePreference };
}
