// Harus sama dengan domain.SearchTerms di backend.
export const MIN_TERM_CHARS = 2;
export const MAX_TERMS = 5;

/** Istilah pencarian: potongan huruf/angka, minimal 2 karakter, maksimum 5. Kosong = belum bisa mencari. */
export function searchTerms(query: string): string[] {
  return query
    .split(/[^\p{L}\p{N}]+/u)
    .filter((t) => [...t].length >= MIN_TERM_CHARS)
    .slice(0, MAX_TERMS);
}

export interface TextPart {
  text: string;
  match: boolean;
}

/** Memecah teks menjadi bagian yang cocok dan tidak cocok dengan istilah (tanpa membedakan huruf besar/kecil). */
export function splitByTerms(text: string, terms: string[]): TextPart[] {
  if (terms.length === 0 || text === '') return [{ text, match: false }];
  const escaped = terms.map((t) => t.replace(/[.*+?^${}()|[\]\\]/g, '\\$&'));
  const pattern = new RegExp(`(${escaped.join('|')})`, 'giu');
  return text
    .split(pattern)
    .filter((part) => part !== '')
    .map((part) => ({ text: part, match: terms.some((t) => t.toLowerCase() === part.toLowerCase()) }));
}
