export const DEVICE_KEY = 'notely-device-id';

const PATTERN = /^[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}$/;

export function normalizeDeviceId(value: string): string {
  return value.trim().toLowerCase();
}

export function isValidDeviceId(value: string): boolean {
  return PATTERN.test(normalizeDeviceId(value));
}

// crypto.randomUUID hanya ada di secure context (HTTPS/localhost); getRandomValues tersedia di mana saja.
function generate(): string {
  if (typeof crypto.randomUUID === 'function') return crypto.randomUUID();
  const b = crypto.getRandomValues(new Uint8Array(16));
  b[6] = (b[6] & 0x0f) | 0x40;
  b[8] = (b[8] & 0x3f) | 0x80;
  const h = [...b].map((x) => x.toString(16).padStart(2, '0')).join('');
  return `${h.slice(0, 8)}-${h.slice(8, 12)}-${h.slice(12, 16)}-${h.slice(16, 20)}-${h.slice(20)}`;
}

// Dipakai bila localStorage diblokir: ID tetap konsisten selama tab terbuka.
let memoryId: string | null = null;

/**
 * ID perangkat anonim. Hanya penanda daftar catatan di server, bukan kredensial akun:
 * siapa pun yang tahu ID ini bisa melihat daftar catatan perangkat tersebut.
 */
export function getDeviceId(): string {
  try {
    const stored = localStorage.getItem(DEVICE_KEY);
    if (stored && isValidDeviceId(stored)) return normalizeDeviceId(stored);
    const id = memoryId ?? generate();
    localStorage.setItem(DEVICE_KEY, id);
    memoryId = null;
    return id;
  } catch {
    memoryId ??= generate();
    return memoryId;
  }
}

/** Mengganti ID perangkat (impor dari perangkat lain). Mengembalikan false bila formatnya tidak valid. */
export function setDeviceId(value: string): boolean {
  if (!isValidDeviceId(value)) return false;
  const id = normalizeDeviceId(value);
  try {
    localStorage.setItem(DEVICE_KEY, id);
  } catch {
    memoryId = id;
  }
  return true;
}
