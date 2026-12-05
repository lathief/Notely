// Harus sama dengan domain.MaxTitleRunes dan domain.MaxContentBytes di backend.
export const MAX_TITLE_CHARS = 255;
export const MAX_CONTENT_BYTES = 1 << 20;

const encoder = new TextEncoder();

/** Mengembalikan pesan error bila judul atau isi melewati batas server, selain itu null. */
export function checkLimits(title: string, content: string): string | null {
  if ([...title].length > MAX_TITLE_CHARS) return `Judul melebihi ${MAX_TITLE_CHARS} karakter.`;
  // Satu unit UTF-16 paling banyak 3 byte UTF-8, jadi hindari meng-encode isi yang pasti muat.
  if (content.length * 3 > MAX_CONTENT_BYTES && encoder.encode(content).length > MAX_CONTENT_BYTES) {
    return 'Isi catatan melebihi batas 1 MiB.';
  }
  return null;
}
