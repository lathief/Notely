import { useMemo } from 'react';
import type { NoteFormat } from '../lib/noteFormat';
import MarkdownView from './MarkdownView';

function prettyJson(content: string): string {
  try {
    return JSON.stringify(JSON.parse(content), null, 2);
  } catch {
    return content;
  }
}

function parseCsv(content: string): string[][] {
  const lines = content.replace(/\r\n?/g, '\n').trim().split('\n');
  const delimiter = lines[0]?.includes('\t') ? '\t' : ',';
  return lines.map((line) =>
    line
      .split(delimiter)
      .map((cell) => cell.trim().replace(/^"(.*)"$/, '$1').replace(/""/g, '"')),
  );
}

function CodeView({ content, language }: { content: string; language: string }) {
  const lines = content.split('\n');
  return (
    <div className="mx-auto w-full max-w-5xl px-4 py-4 md:px-8">
      <div className="overflow-x-auto rounded-lg border border-slate-200 dark:border-slate-700 bg-slate-50 dark:bg-slate-800/50">
        <table className="w-full border-collapse font-mono text-[13px] leading-6">
          <tbody>
            {lines.map((line, idx) => (
              <tr key={idx} className="align-top">
                <td className="w-10 select-none border-r border-slate-200 dark:border-slate-700 bg-slate-100 dark:bg-slate-800 px-2 text-right text-slate-400 dark:text-slate-500 dark:text-slate-400">
                  {idx + 1}
                </td>
                <td className="whitespace-pre px-3 text-slate-800 dark:text-slate-200">{line === '' ? ' ' : line}</td>
              </tr>
            ))}
          </tbody>
        </table>
      </div>
      <p className="mt-2 text-right text-[11px] uppercase tracking-wide text-slate-600 dark:text-slate-400">pratinjau mentah · {language}</p>
    </div>
  );
}

function CsvView({ content }: { content: string }) {
  const rows = useMemo(() => parseCsv(content), [content]);
  if (rows.length === 0) return <p className="p-6 text-sm text-slate-500 dark:text-slate-400">Tabel kosong.</p>;
  const [header, ...body] = rows;
  return (
    <div className="mx-auto w-full max-w-5xl px-4 py-4 md:px-8">
      <div className="overflow-x-auto rounded-lg border border-slate-200 dark:border-slate-700">
        <table className="w-full border-collapse text-left text-sm">
          <thead className="bg-slate-100 dark:bg-slate-800">
            <tr>
              {header.map((cell, idx) => (
                <th key={idx} className="border-b border-slate-200 dark:border-slate-700 px-3 py-2 font-semibold text-slate-900 dark:text-slate-100">{cell}</th>
              ))}
            </tr>
          </thead>
          <tbody>
            {body.map((row, rowIdx) => (
              <tr key={rowIdx} className="border-b border-slate-100 dark:border-slate-800 last:border-0">
                {header.map((_, cellIdx) => (
                  <td key={cellIdx} className="px-3 py-2 align-top text-slate-700 dark:text-slate-300">{row[cellIdx] ?? ''}</td>
                ))}
              </tr>
            ))}
          </tbody>
        </table>
      </div>
      <p className="mt-2 text-right text-[11px] text-slate-400 dark:text-slate-500 dark:text-slate-400">{body.length} baris</p>
    </div>
  );
}

export default function PreviewPane({ content, format }: { content: string; format: NoteFormat }) {
  if (content.trim() === '') {
    return <p className="p-6 text-sm text-slate-500 dark:text-slate-400 md:p-10">Catatan ini kosong.</p>;
  }

  switch (format.id) {
    case 'markdown':
      return <MarkdownView content={content} />;
    case 'json':
      return <CodeView content={prettyJson(content)} language="json" />;
    case 'csv':
      return <CsvView content={content} />;
    default:
      return <CodeView content={content} language={format.language} />;
  }
}
