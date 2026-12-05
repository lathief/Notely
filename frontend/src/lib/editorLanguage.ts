import type { Extension } from '@codemirror/state';
import { StreamLanguage } from '@codemirror/language';

type Loader = () => Promise<Extension>;

const stream = (load: () => Promise<{ [k: string]: unknown }>, name: string): Loader => async () =>
  StreamLanguage.define((await load())[name] as Parameters<typeof StreamLanguage.define>[0]);

// Dimuat lazy supaya bundle awal tidak membawa semua bahasa. Kunci = NoteFormat.language.
const LOADERS: Record<string, Loader> = {
  markdown: async () => (await import('@codemirror/lang-markdown')).markdown(),
  json: async () => (await import('@codemirror/lang-json')).json(),
  javascript: async () => (await import('@codemirror/lang-javascript')).javascript({ jsx: true }),
  typescript: async () => (await import('@codemirror/lang-javascript')).javascript({ jsx: true, typescript: true }),
  python: async () => (await import('@codemirror/lang-python')).python(),
  sql: async () => (await import('@codemirror/lang-sql')).sql(),
  css: async () => (await import('@codemirror/lang-css')).css(),
  html: async () => (await import('@codemirror/lang-html')).html(),
  xml: async () => (await import('@codemirror/lang-xml')).xml(),
  yaml: async () => (await import('@codemirror/lang-yaml')).yaml(),
  java: async () => (await import('@codemirror/lang-java')).java(),
  rust: async () => (await import('@codemirror/lang-rust')).rust(),
  go: async () => (await import('@codemirror/lang-go')).go(),
  shell: stream(() => import('@codemirror/legacy-modes/mode/shell'), 'shell'),
  toml: stream(() => import('@codemirror/legacy-modes/mode/toml'), 'toml'),
  ini: stream(() => import('@codemirror/legacy-modes/mode/properties'), 'properties'),
};

/** Ekstensi bahasa untuk `language` dari detectFormat, atau null (teks polos, CSV, dll). */
export async function loadLanguage(language: string): Promise<Extension | null> {
  const load = LOADERS[language];
  return load ? load() : null;
}

export function hasLanguage(language: string): boolean {
  return language in LOADERS;
}
