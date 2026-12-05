export type NoteFormatId = 'markdown' | 'json' | 'csv' | 'code' | 'text';

export interface NoteFormat {
  id: NoteFormatId;
  label: string;
  extension: string;
  language: string;
}

const EXTENSION_FORMATS: Record<string, { id: NoteFormatId; language: string }> = {
  md: { id: 'markdown', language: 'markdown' },
  markdown: { id: 'markdown', language: 'markdown' },
  mdx: { id: 'markdown', language: 'markdown' },
  json: { id: 'json', language: 'json' },
  csv: { id: 'csv', language: 'csv' },
  tsv: { id: 'csv', language: 'tsv' },
  txt: { id: 'text', language: 'text' },
  log: { id: 'text', language: 'text' },
  ts: { id: 'code', language: 'typescript' },
  tsx: { id: 'code', language: 'typescript' },
  js: { id: 'code', language: 'javascript' },
  jsx: { id: 'code', language: 'javascript' },
  py: { id: 'code', language: 'python' },
  go: { id: 'code', language: 'go' },
  rs: { id: 'code', language: 'rust' },
  java: { id: 'code', language: 'java' },
  sql: { id: 'code', language: 'sql' },
  css: { id: 'code', language: 'css' },
  html: { id: 'code', language: 'html' },
  xml: { id: 'code', language: 'xml' },
  yml: { id: 'code', language: 'yaml' },
  yaml: { id: 'code', language: 'yaml' },
  sh: { id: 'code', language: 'shell' },
  toml: { id: 'code', language: 'toml' },
  ini: { id: 'code', language: 'ini' },
  conf: { id: 'code', language: 'config' },
};

/** Semua nilai `language` yang bisa dihasilkan dari ekstensi judul. */
export const EXTENSION_LANGUAGES = [...new Set(Object.values(EXTENSION_FORMATS).map((f) => f.language))];

const LABEL: Record<NoteFormatId, string> = {
  markdown: 'Markdown',
  json: 'JSON',
  csv: 'CSV',
  code: 'Kode',
  text: 'Teks',
};

function titleExtension(title: string): string {
  const cleaned = title.trim().toLowerCase();
  const match = /\.([a-z0-9]+)$/.exec(cleaned);
  return match ? match[1] : '';
}

function looksLikeMarkdown(content: string): boolean {
  if (/^#{1,6} \S/m.test(content)) return true;
  if (/^```/m.test(content)) return true;
  if (/^\s*[-*+] \S/m.test(content)) return true;
  if (/^\s*\d+\. \S/m.test(content)) return true;
  if (/^\s*>\s?\S/m.test(content)) return true;
  return false;
}

function looksLikeJson(content: string): boolean {
  const trimmed = content.trim();
  if (!trimmed.startsWith('{') && !trimmed.startsWith('[')) return false;
  try {
    JSON.parse(trimmed);
    return true;
  } catch {
    return false;
  }
}

function looksLikeCsv(content: string): boolean {
  const lines = content.trim().split(/\r?\n/);
  if (lines.length < 2) return false;
  const sample = lines.slice(0, 5);
  const delimiter = sample[0].includes('\t') ? '\t' : ',';
  const counts = sample.map((line) => line.split(delimiter).length);
  return counts[0] > 1 && counts.every((count) => count === counts[0]);
}

export function detectFormat(title: string, content: string): NoteFormat {
  const ext = titleExtension(title);
  const byExtension = EXTENSION_FORMATS[ext];
  if (byExtension) {
    return {
      ...byExtension,
      label: byExtension.id === 'code' ? `Kode (${ext})` : LABEL[byExtension.id],
      extension: ext,
    };
  }

  const contentFormat: NoteFormatId = looksLikeJson(content)
    ? 'json'
    : looksLikeMarkdown(content)
      ? 'markdown'
      : looksLikeCsv(content)
        ? 'csv'
        : 'text';

  return {
    id: contentFormat,
    label: LABEL[contentFormat],
    extension: contentFormat === 'markdown' ? 'md' : contentFormat === 'json' ? 'json' : contentFormat === 'csv' ? 'csv' : 'txt',
    language: contentFormat,
  };
}

export function previewableFormat(format: NoteFormat): boolean {
  return format.id !== 'text' || format.extension !== 'txt';
}

export function downloadFileName(title: string, format: NoteFormat): string {
  const base = title.trim().replace(/[\\/:*?"<>|]+/g, '-').replace(/\s+/g, '-');
  if (!base) return `catatan.${format.extension}`;
  const ext = titleExtension(base);
  if (ext) return base;
  return `${base}.${format.extension}`;
}

export const IMPORT_ACCEPT =
  '.md,.markdown,.mdx,.txt,.log,.json,.csv,.tsv,.yml,.yaml,.toml,.ini,.conf,' +
  '.ts,.tsx,.js,.jsx,.py,.go,.rs,.java,.sql,.css,.html,.xml,.sh';
