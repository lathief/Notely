export interface TextChange {
  from: number;
  to: number;
  insert: string;
}

/**
 * Perubahan minimal (satu rentang) yang mengubah `current` menjadi `next`, atau null bila sama.
 * Dipakai agar pembaruan dari luar (kolaborator, impor) tidak menggeser kursor pengguna secara paksa.
 */
export function diffChange(current: string, next: string): TextChange | null {
  if (current === next) return null;
  const max = Math.min(current.length, next.length);
  let start = 0;
  while (start < max && current.charCodeAt(start) === next.charCodeAt(start)) start++;
  let endCurrent = current.length;
  let endNext = next.length;
  while (endCurrent > start && endNext > start && current.charCodeAt(endCurrent - 1) === next.charCodeAt(endNext - 1)) {
    endCurrent--;
    endNext--;
  }
  // Jangan memotong di tengah surrogate pair (emoji), karena CodeMirror menganggapnya satu karakter.
  if (start > 0 && isHighSurrogate(current.charCodeAt(start - 1))) start--;
  if (endNext < next.length && isLowSurrogate(next.charCodeAt(endNext)) && endNext > start) {
    endCurrent++;
    endNext++;
  }
  return { from: start, to: endCurrent, insert: next.slice(start, endNext) };
}

function isHighSurrogate(code: number) {
  return code >= 0xd800 && code <= 0xdbff;
}

function isLowSurrogate(code: number) {
  return code >= 0xdc00 && code <= 0xdfff;
}
