import { useTheme } from '../hooks/useTheme';
import { nextPreference, type ThemePreference } from '../lib/theme';
import { btnGhost } from '../lib/ui';

const LABEL: Record<ThemePreference, string> = {
  system: 'Tema: Sistem',
  light: 'Tema: Terang',
  dark: 'Tema: Gelap',
};

export default function ThemeToggle({ className = '' }: { className?: string }) {
  const { preference, setPreference } = useTheme();
  return (
    <button
      type="button"
      onClick={() => setPreference(nextPreference(preference))}
      title="Ganti tema (Sistem, Terang, Gelap)"
      className={`${btnGhost} ${className}`}
    >
      {LABEL[preference]}
    </button>
  );
}
