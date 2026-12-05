import type { ReactNode } from 'react';

const FENCE = /^```\s*([\w+-]*)\s*$/;
const HEADING = /^(#{1,6})\s+(.*)$/;
const HR = /^\s*([-*_])(\s*\1){2,}\s*$/;
const QUOTE = /^\s*>\s?/;
const UL_ITEM = /^\s*[-*+]\s+(.*)$/;
const OL_ITEM = /^\s*\d+[.)]\s+(.*)$/;
const TASK_ITEM = /^\[([ xX])\]\s+(.*)$/;
const TABLE_SEPARATOR = /^\s*\|?[\s:|-]*-[\s:|-]*\|?\s*$/;

const INLINE_SOURCE = '(`[^`]+`)|(\\*\\*[^*]+\\*\\*)|(__[^_]+__)|(~~[^~]+~~)|(\\*[^*\\n]+\\*)|(_[^_\\n]+_)|(\\[([^\\]]+)\\]\\(([^)\\s]+)\\))';

const LINK_SAFE = /^(https?:\/\/|mailto:|#|\/)/i;

function renderInline(text: string, keyPrefix: string): ReactNode[] {
  const nodes: ReactNode[] = [];
  const pattern = new RegExp(INLINE_SOURCE, 'g');
  let last = 0;
  let index = 0;
  let match: RegExpExecArray | null;

  while ((match = pattern.exec(text)) !== null) {
    if (match.index < last) {
      pattern.lastIndex = last;
      continue;
    }
    if (match.index > last) nodes.push(text.slice(last, match.index));
    const token = match[0];
    const key = `${keyPrefix}-i${index++}`;

    if (token.startsWith('`')) {
      nodes.push(
        <code key={key} className="rounded bg-slate-100 dark:bg-slate-800 px-1.5 py-0.5 font-mono text-[0.9em] text-slate-800 dark:text-slate-200">
          {token.slice(1, -1)}
        </code>,
      );
    } else if (token.startsWith('**') || token.startsWith('__')) {
      nodes.push(<strong key={key} className="font-semibold text-slate-900 dark:text-slate-100">{renderInline(token.slice(2, -2), key)}</strong>);
    } else if (token.startsWith('~~')) {
      nodes.push(<del key={key} className="text-slate-500 dark:text-slate-400">{renderInline(token.slice(2, -2), key)}</del>);
    } else if (token.startsWith('[')) {
      const label = match[8] ?? '';
      const href = match[9] ?? '';
      nodes.push(
        LINK_SAFE.test(href) ? (
          <a
            key={key}
            href={href}
            target="_blank"
            rel="noreferrer noopener"
            className="text-blue-700 underline decoration-blue-300 underline-offset-2 hover:text-blue-900 dark:text-blue-400 dark:decoration-blue-700 dark:hover:text-blue-300"
          >
            {label}
          </a>
        ) : (
          <span key={key}>{label}</span>
        ),
      );
    } else {
      nodes.push(<em key={key} className="italic">{renderInline(token.slice(1, -1), key)}</em>);
    }
    last = match.index + token.length;
  }

  if (last < text.length) nodes.push(text.slice(last));
  return nodes;
}

function splitRow(line: string): string[] {
  return line
    .trim()
    .replace(/^\|/, '')
    .replace(/\|$/, '')
    .split('|')
    .map((cell) => cell.trim());
}

function isBlockStart(line: string): boolean {
  return (
    FENCE.test(line) ||
    HEADING.test(line) ||
    HR.test(line) ||
    QUOTE.test(line) ||
    UL_ITEM.test(line) ||
    OL_ITEM.test(line) ||
    line.trimStart().startsWith('|')
  );
}

export function renderMarkdown(source: string): ReactNode[] {
  const lines = source.replace(/\r\n?/g, '\n').split('\n');
  const blocks: ReactNode[] = [];
  let i = 0;

  const pushParagraph = (buffer: string[]) => {
    if (buffer.length === 0) return;
    const text = buffer.join('\n');
    const parts = text.split('\n');
    blocks.push(
      <p key={`p${blocks.length}`} className="my-3 leading-7 text-slate-700 dark:text-slate-300">
        {parts.map((part, idx) => (
          <span key={idx}>
            {renderInline(part, `p${blocks.length}-${idx}`)}
            {idx < parts.length - 1 ? <br /> : null}
          </span>
        ))}
      </p>,
    );
  };

  while (i < lines.length) {
    const line = lines[i];

    if (line.trim() === '') {
      i += 1;
      continue;
    }

    const fence = FENCE.exec(line);
    if (fence) {
      const code: string[] = [];
      i += 1;
      while (i < lines.length && !FENCE.test(lines[i])) {
        code.push(lines[i]);
        i += 1;
      }
      i += 1;
      blocks.push(
        <div key={`c${blocks.length}`} className="my-4 overflow-hidden rounded-lg border border-slate-200 dark:border-slate-700 bg-slate-900 dark:bg-slate-950">
          {fence[1] ? (
            <div className="border-b border-slate-700 px-4 py-1.5 font-mono text-[11px] uppercase tracking-wide text-slate-400">
              {fence[1]}
            </div>
          ) : null}
          <pre className="overflow-x-auto p-4 font-mono text-[13px] leading-6 text-slate-100">
            <code>{code.join('\n')}</code>
          </pre>
        </div>,
      );
      continue;
    }

    const heading = HEADING.exec(line);
    if (heading) {
      const level = heading[1].length;
      const text = heading[2].trim();
      const key = `h${blocks.length}`;
      const size =
        level === 1
          ? 'mt-6 mb-3 text-2xl font-bold text-slate-900 dark:text-slate-100'
          : level === 2
            ? 'mt-6 mb-2 text-xl font-semibold text-slate-900 dark:text-slate-100'
            : 'mt-5 mb-2 text-base font-semibold text-slate-900 dark:text-slate-100';
      blocks.push(
        level === 1 ? (
          <h1 key={key} className={size}>{renderInline(text, key)}</h1>
        ) : level === 2 ? (
          <h2 key={key} className={size}>{renderInline(text, key)}</h2>
        ) : level === 3 ? (
          <h3 key={key} className={size}>{renderInline(text, key)}</h3>
        ) : level === 4 ? (
          <h4 key={key} className={size}>{renderInline(text, key)}</h4>
        ) : level === 5 ? (
          <h5 key={key} className={size}>{renderInline(text, key)}</h5>
        ) : (
          <h6 key={key} className={size}>{renderInline(text, key)}</h6>
        ),
      );
      i += 1;
      continue;
    }

    if (HR.test(line)) {
      blocks.push(<hr key={`r${blocks.length}`} className="my-6 border-slate-200 dark:border-slate-700" />);
      i += 1;
      continue;
    }

    if (QUOTE.test(line)) {
      const quoted: string[] = [];
      while (i < lines.length && QUOTE.test(lines[i])) {
        quoted.push(lines[i].replace(QUOTE, ''));
        i += 1;
      }
      blocks.push(
        <blockquote key={`q${blocks.length}`} className="my-4 border-l-4 border-slate-300 dark:border-slate-600 bg-slate-50 dark:bg-slate-800/50 py-1 pl-4 text-slate-600 dark:text-slate-400">
          {renderMarkdown(quoted.join('\n'))}
        </blockquote>,
      );
      continue;
    }

    if (line.trimStart().startsWith('|') && i + 1 < lines.length && TABLE_SEPARATOR.test(lines[i + 1])) {
      const header = splitRow(line);
      i += 2;
      const rows: string[][] = [];
      while (i < lines.length && lines[i].trimStart().startsWith('|')) {
        rows.push(splitRow(lines[i]));
        i += 1;
      }
      blocks.push(
        <div key={`t${blocks.length}`} className="my-4 overflow-x-auto">
          <table className="w-full border-collapse text-left text-sm">
            <thead>
              <tr className="border-b border-slate-300 dark:border-slate-600">
                {header.map((cell, idx) => (
                  <th key={idx} className="px-3 py-2 font-semibold text-slate-900 dark:text-slate-100">{renderInline(cell, `th${idx}`)}</th>
                ))}
              </tr>
            </thead>
            <tbody>
              {rows.map((row, rowIdx) => (
                <tr key={rowIdx} className="border-b border-slate-100 dark:border-slate-800">
                  {header.map((_, cellIdx) => (
                    <td key={cellIdx} className="px-3 py-2 align-top text-slate-700 dark:text-slate-300">
                      {renderInline(row[cellIdx] ?? '', `td${rowIdx}-${cellIdx}`)}
                    </td>
                  ))}
                </tr>
              ))}
            </tbody>
          </table>
        </div>,
      );
      continue;
    }

    if (UL_ITEM.test(line) || OL_ITEM.test(line)) {
      const ordered = OL_ITEM.test(line);
      const items: string[] = [];
      while (i < lines.length) {
        const current = lines[i];
        const item = ordered ? OL_ITEM.exec(current) : UL_ITEM.exec(current);
        if (!item) break;
        items.push(item[1]);
        i += 1;
      }
      const itemNodes = items.map((item, idx) => {
        const task = !ordered ? TASK_ITEM.exec(item) : null;
        if (task) {
          const done = task[1] !== ' ';
          return (
            <li key={idx} className="-ml-5 my-1 flex list-none items-start gap-2 leading-7 text-slate-700 dark:text-slate-300">
              <input type="checkbox" checked={done} readOnly disabled aria-label={done ? 'Selesai' : 'Belum selesai'} className="mt-2" />
              <span className={done ? 'text-slate-500 line-through dark:text-slate-500' : ''}>{renderInline(task[2], `li${idx}`)}</span>
            </li>
          );
        }
        return (
          <li key={idx} className="my-1 leading-7 text-slate-700 dark:text-slate-300">{renderInline(item, `li${idx}`)}</li>
        );
      });
      blocks.push(
        ordered ? (
          <ol key={`o${blocks.length}`} className="my-3 list-decimal space-y-0.5 pl-6">{itemNodes}</ol>
        ) : (
          <ul key={`u${blocks.length}`} className="my-3 list-disc space-y-0.5 pl-6">{itemNodes}</ul>
        ),
      );
      continue;
    }

    const paragraph: string[] = [];
    while (i < lines.length && lines[i].trim() !== '' && !isBlockStart(lines[i])) {
      paragraph.push(lines[i].trim());
      i += 1;
    }
    if (paragraph.length > 0) {
      pushParagraph(paragraph);
      continue;
    }

    i += 1;
  }

  return blocks;
}

export default function MarkdownView({ content }: { content: string }) {
  if (content.trim() === '') {
    return <p className="p-6 text-sm text-slate-500 dark:text-slate-400 md:p-10">Catatan ini kosong.</p>;
  }
  return <div className="mx-auto w-full max-w-3xl break-words px-6 py-6 text-[15px] md:px-10 md:py-8">{renderMarkdown(content)}</div>;
}
