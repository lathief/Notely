// Harus sama dengan domain.NormalizeTag di backend.
export const MAX_TAG_CHARS = 32;
export const MAX_TAGS_PER_NOTE = 10;

const PATTERN = /^[\p{L}\p{N}_-]+$/u;

/** Bentuk tersimpan sebuah tag, atau null bila tidak valid. */
export function normalizeTag(input: string): string | null {
  const tag = input.trim().replace(/^#/, '').toLowerCase().split(/\s+/).filter(Boolean).join('-');
  const length = [...tag].length;
  if (length === 0 || length > MAX_TAG_CHARS || !PATTERN.test(tag)) return null;
  return tag;
}
