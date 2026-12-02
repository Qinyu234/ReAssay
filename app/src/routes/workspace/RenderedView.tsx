/**
 * Source ↔ Rendered reading surface (`frontend.md` §0 Obsidian/Typora row,
 * §4.1 `RenderedView`; `docs/ui_design.md` §4 "Rendered view").
 *
 * Two hard safety rules and one anti-flash rule:
 *  - scripts off: `sandbox` carries **no** `allow-scripts` and no
 *    `allow-same-origin`, so model-authored HTML cannot execute or reach the
 *    gateway's origin;
 *  - the injected document sets bg.base + color-scheme from the active theme
 *    in the first inline style, *before* any content (ui_design.md §6);
 *  - swaps are double-buffered: the new frame mounts at opacity 0 over the old,
 *    fades in, and only then does the old one unmount.
 *
 * Markdown is rendered by a small local renderer rather than a dependency: the
 * subset here is headings/emphasis/code/lists/links/tables, which is what the
 * fixture documents use, and it keeps the trust boundary visible.
 */

import { useEffect, useRef, useState } from 'react';
import { currentMode, tokenSets, tokens } from '../../theme/tokens';

interface RenderedViewProps {
  /** Markdown or HTML source at the current pin. */
  content: string;
  /** `index.md` / `report.html` etc. Controls the rendering path. */
  path: string;
  /** Identifies the (path, snap) pair; a change triggers the fade. */
  token: string;
}

export function RenderedView({ content, path, token }: RenderedViewProps) {
  const isHtml = /\.html?$/i.test(path);
  const { html, blocks } = isHtml
    ? { html: sanitizeHtml(content), blocks: 0 }
    : renderMarkdown(content);

  return <FrameBuffer token={token} title={path} html={html} isHtml={isHtml} blockCount={blocks} />;
}

/**
 * Double-buffered iframe host. Two frames coexist for one 120ms fade; the
 * outgoing one is only removed after its replacement is visible.
 */
function FrameBuffer({
  token,
  title,
  html,
  isHtml,
  blockCount,
}: {
  token: string;
  title: string;
  html: string;
  isHtml: boolean;
  blockCount: number;
}) {
  const [frames, setFrames] = useState<{ token: string; html: string; phase: 'in' | 'out' }[]>([
    { token, html, phase: 'in' },
  ]);
  const lastToken = useRef(token);

  useEffect(() => {
    if (lastToken.current === token) {
      setFrames((prev) => prev.map((f) => (f.token === token ? { ...f, html } : f)));
      return;
    }
    lastToken.current = token;
    setFrames((prev) => [
      ...prev.map((f) => ({ ...f, phase: 'out' as const })),
      { token, html, phase: 'in' as const },
    ]);
    const timer = setTimeout(() => {
      setFrames((prev) => prev.filter((f) => f.token === token));
    }, tokens.motion.panel + 20);
    return () => clearTimeout(timer);
  }, [token, html]);

  return (
    <div className="rendered-scroll">
      {frames.map((frame) => (
        <iframe
          key={frame.token}
          className="sandbox-frame rendered-frame"
          title={`${title} (rendered)`}
          /* No allow-scripts, no allow-same-origin: model HTML cannot execute
             or read anything from the gateway origin. */
          sandbox=""
          srcDoc={wrapDocument(frame.html)}
          style={{
            opacity: frame.phase === 'in' ? 1 : 0,
            position: frames.length > 1 && frame.phase === 'out' ? 'absolute' : 'relative',
            inset: frame.phase === 'out' ? 0 : undefined,
            transition: `opacity ${tokens.motion.panel}ms ${tokens.motion.easing.out}`,
          }}
        />
      ))}
      <div className="rendered-foot">
        <span className="mono">{isHtml ? 'sandboxed html' : 'markdown'}</span>
        <span className="dim">·</span>
        <span>scripts disabled</span>
        {blockCount > 0 ? (
          <>
            <span className="dim">·</span>
            <span>{blockCount} blocks</span>
          </>
        ) : null}
      </div>
    </div>
  );
}

/**
 * The document template. Background + color-scheme are FIRST in head so
 * pre-content paint matches the workbench theme (ui_design.md §6).
 */
function wrapDocument(bodyHtml: string): string {
  const mode = currentMode();
  const t = tokenSets[mode];
  const scheme = mode === 'dark' ? 'dark' : 'light';
  return `<!doctype html>
<html lang="en" data-theme="${mode}">
<head>
<meta charset="utf-8" />
<meta name="color-scheme" content="${scheme}" />
<style>
  html, body { background: ${t.bg.base}; color-scheme: ${scheme}; margin: 0; }
  body {
    color: ${t.fg.secondary};
    font-family: "Source Han Sans SC", "Noto Sans SC", "Segoe UI", system-ui, sans-serif;
    font-size: 16px;
    line-height: 1.5;
    padding: 24px 28px 40px;
    max-width: 720px;
    margin: 0 auto;
    opacity: 0;
    animation: reveal 150ms cubic-bezier(0.16,1,0.3,1) forwards;
  }
  @keyframes reveal { to { opacity: 1; } }
  @media (prefers-reduced-motion: reduce) { body { animation: none; opacity: 1; } }
  h1, h2, h3, h4 { color: ${t.fg.primary}; font-weight: 600; line-height: 1.3; margin: 1.6em 0 0.5em; }
  h1 { font-size: 20px; margin-top: 0; }
  h2 { font-size: 16px; }
  h3 { font-size: 14px; text-transform: uppercase; letter-spacing: 0.06em; color: ${t.fg.muted}; }
  p, li { color: ${t.fg.secondary}; }
  a { color: ${t.accent}; }
  code {
    font-family: "JetBrains Mono", Consolas, monospace;
    font-size: 14px;
    background: ${t.bg.inset};
    padding: 1px 4px;
    border-radius: 4px;
    color: ${t.fg.primary};
  }
  pre {
    background: ${t.bg.inset};
    padding: 12px 14px;
    border-radius: 6px;
    overflow-x: auto;
    border: 1px solid color-mix(in srgb, ${t.fg.faint} 40%, transparent);
  }
  pre code { background: none; padding: 0; }
  blockquote {
    margin: 1em 0;
    padding: 0 0 0 12px;
    border-left: 2px solid ${t.fg.faint};
    color: ${t.fg.muted};
  }
  table { border-collapse: collapse; width: 100%; margin: 1em 0; font-size: 14px; }
  th, td { text-align: left; padding: 5px 8px; border-bottom: 1px solid color-mix(in srgb, ${t.fg.faint} 40%, transparent); }
  th { color: ${t.fg.muted}; font-weight: 600; text-transform: uppercase; font-size: 13px; letter-spacing: 0.05em; }
  hr { border: 0; border-top: 1px solid color-mix(in srgb, ${t.fg.faint} 40%, transparent); margin: 1.6em 0; }
  ul, ol { padding-left: 1.4em; }
  li { margin: 0.2em 0; }
  img { max-width: 100%; }
</style>
</head>
<body>${bodyHtml}</body>
</html>`;
}

/* ------------------------------------------------------------------ */
/* Minimal, safe markdown subset                                       */
/* ------------------------------------------------------------------ */

function escapeHtml(text: string): string {
  return text
    .replace(/&/g, '&amp;')
    .replace(/</g, '&lt;')
    .replace(/>/g, '&gt;')
    .replace(/"/g, '&quot;');
}

/**
 * Block-level markdown → HTML. Deliberately small: fenced code, headings,
 * tables, lists, blockquotes, hr, paragraphs. Inline emphasis and code spans are
 * applied per line after escaping, so no raw HTML ever passes through.
 */
export function renderMarkdown(source: string): { html: string; blocks: number } {
  const lines = source.split('\n');
  const out: string[] = [];
  let i = 0;
  let blocks = 0;

  const inline = (text: string): string =>
    escapeHtml(text)
      .replace(/`([^`]+)`/g, '<code>$1</code>')
      .replace(/\*\*([^*]+)\*\*/g, '<strong>$1</strong>')
      .replace(/(^|[^*])\*([^*]+)\*/g, '$1<em>$2</em>')
      .replace(/\[([^\]]+)\]\(([^)\s]+)\)/g, (_m, label, href) => {
        const safe = String(href).startsWith('http') ? href : '#';
        return `<a href="${safe}" rel="noreferrer noopener">${label}</a>`;
      });

  while (i < lines.length) {
    const line = lines[i];

    // Fenced code
    const fence = line.match(/^```(\w*)/);
    if (fence) {
      const lang = fence[1];
      const code: string[] = [];
      i++;
      while (i < lines.length && !lines[i].startsWith('```')) {
        code.push(lines[i]);
        i++;
      }
      i++; // closing fence
      out.push(
        `<pre><code${lang ? ` class="lang-${escapeHtml(lang)}"` : ''}>${escapeHtml(code.join('\n'))}</code></pre>`,
      );
      blocks++;
      continue;
    }

    // Heading
    const heading = line.match(/^(#{1,6})\s+(.*)$/);
    if (heading) {
      const level = heading[1].length;
      out.push(`<h${level}>${inline(heading[2])}</h${level}>`);
      blocks++;
      i++;
      continue;
    }

    // Horizontal rule
    if (/^---+$/.test(line.trim())) {
      out.push('<hr />');
      blocks++;
      i++;
      continue;
    }

    // Table
    if (line.includes('|') && /^\s*\|?[\s:-]+\|[\s:|-]*$/.test(lines[i + 1] ?? '')) {
      const header = splitRow(line);
      i += 2;
      const rows: string[][] = [];
      while (i < lines.length && lines[i].includes('|')) {
        rows.push(splitRow(lines[i]));
        i++;
      }
      out.push(
        `<table><thead><tr>${header.map((h) => `<th>${inline(h)}</th>`).join('')}</tr></thead><tbody>${rows
          .map((row) => `<tr>${row.map((cell) => `<td>${inline(cell)}</td>`).join('')}</tr>`)
          .join('')}</tbody></table>`,
      );
      blocks++;
      continue;
    }

    // Blockquote
    if (line.startsWith('> ')) {
      const quote: string[] = [];
      while (i < lines.length && lines[i].startsWith('> ')) {
        quote.push(lines[i].slice(2));
        i++;
      }
      out.push(`<blockquote>${inline(quote.join(' '))}</blockquote>`);
      blocks++;
      continue;
    }

    // Lists (flat, which is what the fixtures use)
    if (/^\s*([-*]|\d+\.)\s+/.test(line)) {
      const ordered = /^\s*\d+\./.test(line);
      const items: string[] = [];
      while (i < lines.length && /^\s*([-*]|\d+\.)\s+/.test(lines[i])) {
        items.push(lines[i].replace(/^\s*([-*]|\d+\.)\s+/, ''));
        i++;
      }
      const tag = ordered ? 'ol' : 'ul';
      out.push(`<${tag}>${items.map((item) => `<li>${inline(item)}</li>`).join('')}</${tag}>`);
      blocks++;
      continue;
    }

    // Blank
    if (line.trim() === '') {
      i++;
      continue;
    }

    // Paragraph
    const para: string[] = [];
    while (
      i < lines.length &&
      lines[i].trim() !== '' &&
      !/^(#{1,6}\s|```|>\s|---+$)/.test(lines[i]) &&
      !/^\s*([-*]|\d+\.)\s+/.test(lines[i])
    ) {
      para.push(lines[i]);
      i++;
    }
    out.push(`<p>${inline(para.join(' '))}</p>`);
    blocks++;
  }

  return { html: out.join('\n'), blocks };
}

function splitRow(line: string): string[] {
  return line
    .trim()
    .replace(/^\|/, '')
    .replace(/\|$/, '')
    .split('|')
    .map((cell) => cell.trim());
}

/**
 * Strip anything executable from HTML before it reaches the sandbox. The
 * sandbox already blocks scripts; this is defence in depth plus the "no
 * scripts" promise being visible in the source, not only in the attribute.
 */
export function sanitizeHtml(source: string): string {
  return source
    .replace(/<script[\s\S]*?<\/script>/gi, '')
    .replace(/<script[^>]*\/>/gi, '')
    .replace(/\son\w+\s*=\s*("[^"]*"|'[^']*'|[^\s>]+)/gi, '')
    .replace(/javascript:/gi, '')
    .replace(/<iframe[\s\S]*?<\/iframe>/gi, '')
    .replace(/<object[\s\S]*?<\/object>/gi, '')
    .replace(/<embed[^>]*>/gi, '');
}
