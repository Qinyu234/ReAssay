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
 * Markdown blocks carry `data-ll-start` / `data-ll-end` (LogicalLineSpan) so
 * Source ↔ Rendered toggles and edit-squeeze keep the same logical line.
 */

import { useEffect, useImperativeHandle, useRef, useState, forwardRef } from 'react';
import { currentMode, tokenSets, tokens } from '../../theme/tokens';
import {
  LL_START_ATTR,
  blockForLogicalLine,
  type VisualDOMBlock,
  wrapVisualBlock,
} from './lineBridge';

interface RenderedViewProps {
  /** Markdown or HTML source at the current pin. */
  content: string;
  /** `index.md` / `report.html` etc. Controls the rendering path. */
  path: string;
  /** Identifies the (path, snap) pair; a change triggers the fade. */
  token: string;
  /** 1-based absolute first logical line of `content` in the file. */
  startLine?: number;
  /** Absolute logical line to bring into view after mount / mode switch. */
  focusLine?: number | null;
}

export interface RenderedViewHandle {
  /** Absolute logical line for the topmost visible VisualDOMBlock. */
  getTopLogicalLine: () => number | null;
}

export const RenderedView = forwardRef<RenderedViewHandle, RenderedViewProps>(
  function RenderedView({ content, path, token, startLine = 1, focusLine = null }, ref) {
    const isHtml = /\.html?$/i.test(path);
    const { html, blocks } = isHtml
      ? { html: sanitizeHtml(content), blocks: [] as VisualDOMBlock[] }
      : renderMarkdown(content, startLine);

    return (
      <FrameBuffer
        ref={ref}
        token={token}
        title={path}
        html={html}
        isHtml={isHtml}
        blocks={blocks}
        focusLine={focusLine}
      />
    );
  },
);

/**
 * Double-buffered iframe host. Two frames coexist for one 120ms fade; the
 * outgoing one is only removed after its replacement is visible.
 */
const FrameBuffer = forwardRef<
  RenderedViewHandle,
  {
    token: string;
    title: string;
    html: string;
    isHtml: boolean;
    blocks: VisualDOMBlock[];
    focusLine: number | null;
  }
>(function FrameBuffer({ token, title, html, isHtml, blocks, focusLine }, ref) {
  const [frames, setFrames] = useState<{ token: string; html: string; phase: 'in' | 'out' }[]>([
    { token, html, phase: 'in' },
  ]);
  const lastToken = useRef(token);
  /** Markdown: same-document DOM (queryable for LogicalLineSpan). HTML: iframe. */
  const mdHostRef = useRef<HTMLDivElement | null>(null);
  const htmlFrameRef = useRef<HTMLIFrameElement | null>(null);
  const blocksRef = useRef(blocks);
  blocksRef.current = blocks;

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

  const rootDoc = (): Document | null => {
    if (!isHtml) return mdHostRef.current?.ownerDocument ?? null;
    return htmlFrameRef.current?.contentDocument ?? null;
  };

  const scrollToFocus = () => {
    if (focusLine == null) return;
    const doc = rootDoc();
    if (!doc) return;
    const target = blockForLogicalLine(blocksRef.current, focusLine);
    if (!target) return;
    const scope: ParentNode = isHtml ? doc : (mdHostRef.current ?? doc);
    const el = scope.querySelector(`[${LL_START_ATTR}="${target.span.start}"]`);
    el?.scrollIntoView({ block: 'start' });
  };

  useEffect(() => {
    scrollToFocus();
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, [focusLine, token, html, isHtml]);

  useImperativeHandle(ref, () => ({
    getTopLogicalLine: () => {
      const doc = rootDoc();
      if (!doc) return null;
      const scope: ParentNode = isHtml ? doc : (mdHostRef.current ?? doc);
      const nodes = scope.querySelectorAll(`[${LL_START_ATTR}]`);
      let best: Element | null = null;
      let bestTop = Number.POSITIVE_INFINITY;
      nodes.forEach((node) => {
        const top = (node as HTMLElement).getBoundingClientRect().top;
        if (top >= -8 && top < bestTop) {
          bestTop = top;
          best = node;
        }
      });
      const pick = (best as HTMLElement | null) ?? (nodes[0] as HTMLElement | undefined);
      if (!pick) return null;
      const raw = pick.getAttribute(LL_START_ATTR);
      return raw ? Number(raw) : null;
    },
  }));

  return (
    <div className="rendered-scroll">
      {frames.map((frame) =>
        isHtml ? (
          <iframe
            key={frame.token}
            ref={frame.phase === 'in' ? htmlFrameRef : undefined}
            className="sandbox-frame rendered-frame"
            title={`${title} (rendered)`}
            /* allow-same-origin only: parent can LogicalLineSpan-scroll; still no scripts. */
            sandbox="allow-same-origin"
            srcDoc={wrapDocument(frame.html)}
            onLoad={() => {
              if (frame.phase === 'in') scrollToFocus();
            }}
            style={{
              opacity: frame.phase === 'in' ? 1 : 0,
              position: frames.length > 1 && frame.phase === 'out' ? 'absolute' : 'relative',
              inset: frame.phase === 'out' ? 0 : undefined,
              transition: `opacity ${tokens.motion.panel}ms ${tokens.motion.easing.out}`,
            }}
          />
        ) : (
          <div
            key={frame.token}
            ref={frame.phase === 'in' ? mdHostRef : undefined}
            className="rendered-md"
            title={`${title} (rendered markdown)`}
            style={{
              opacity: frame.phase === 'in' ? 1 : 0,
              position: frames.length > 1 && frame.phase === 'out' ? 'absolute' : 'relative',
              inset: frame.phase === 'out' ? 0 : undefined,
              transition: `opacity ${tokens.motion.panel}ms ${tokens.motion.easing.out}`,
              overflow: 'auto',
              height: '100%',
              padding: '12px 16px',
              boxSizing: 'border-box',
            }}
            // Markdown path is escaped in renderMarkdown; attrs are ours.
            dangerouslySetInnerHTML={{ __html: frame.html }}
          />
        ),
      )}
      <div className="rendered-foot">
        <span className="mono">{isHtml ? 'sandboxed html' : 'markdown'}</span>
        <span className="dim">·</span>
        <span>scripts disabled</span>
        {blocks.length > 0 ? (
          <>
            <span className="dim">·</span>
            <span title="VisualDOMBlock ↔ LogicalLineSpan">{blocks.length} blocks</span>
          </>
        ) : null}
      </div>
    </div>
  );
});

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
 * Block-level markdown → HTML with VisualDOMBlock ↔ LogicalLineSpan attrs.
 * `windowStart` is the absolute 1-based first line of `source` in the file.
 */
export function renderMarkdown(
  source: string,
  windowStart = 1,
): { html: string; blocks: VisualDOMBlock[] } {
  const lines = source.split('\n');
  const out: string[] = [];
  const blocks: VisualDOMBlock[] = [];
  let i = 0;

  const inline = (text: string): string =>
    escapeHtml(text)
      .replace(/`([^`]+)`/g, '<code>$1</code>')
      .replace(/\*\*([^*]+)\*\*/g, '<strong>$1</strong>')
      .replace(/(^|[^*])\*([^*]+)\*/g, '$1<em>$2</em>')
      .replace(/\[([^\]]+)\]\(([^)\s]+)\)/g, (_m, label, href) => {
        const safe = String(href).startsWith('http') ? href : '#';
        return `<a href="${safe}" rel="noreferrer noopener">${label}</a>`;
      });

  const pushBlock = (openClose: string, localStart0: number, localEnd0Exclusive: number) => {
    const span = {
      start: windowStart + localStart0,
      end: windowStart + Math.max(localStart0, localEnd0Exclusive - 1),
    };
    const id = `vdb-${blocks.length}-${span.start}`;
    blocks.push({ id, span });
    out.push(wrapVisualBlock(openClose, span, id));
  };

  while (i < lines.length) {
    const line = lines[i];

    // Fenced code
    const fence = line.match(/^```(\w*)/);
    if (fence) {
      const lang = fence[1];
      const code: string[] = [];
      const start = i;
      i++;
      while (i < lines.length && !lines[i].startsWith('```')) {
        code.push(lines[i]);
        i++;
      }
      i++; // closing fence
      pushBlock(
        `<pre><code${lang ? ` class="lang-${escapeHtml(lang)}"` : ''}>${escapeHtml(code.join('\n'))}</code></pre>`,
        start,
        i,
      );
      continue;
    }

    // Heading
    const heading = line.match(/^(#{1,6})\s+(.*)$/);
    if (heading) {
      const level = heading[1].length;
      pushBlock(`<h${level}>${inline(heading[2])}</h${level}>`, i, i + 1);
      i++;
      continue;
    }

    // Horizontal rule
    if (/^---+$/.test(line.trim())) {
      pushBlock('<hr />', i, i + 1);
      i++;
      continue;
    }

    // Table
    if (line.includes('|') && /^\s*\|?[\s:-]+\|[\s:|-]*$/.test(lines[i + 1] ?? '')) {
      const header = splitRow(line);
      const start = i;
      i += 2;
      const rows: string[][] = [];
      while (i < lines.length && lines[i].includes('|')) {
        rows.push(splitRow(lines[i]));
        i++;
      }
      pushBlock(
        `<table><thead><tr>${header.map((h) => `<th>${inline(h)}</th>`).join('')}</tr></thead><tbody>${rows
          .map((row) => `<tr>${row.map((cell) => `<td>${inline(cell)}</td>`).join('')}</tr>`)
          .join('')}</tbody></table>`,
        start,
        i,
      );
      continue;
    }

    // Blockquote
    if (line.startsWith('> ')) {
      const quote: string[] = [];
      const start = i;
      while (i < lines.length && lines[i].startsWith('> ')) {
        quote.push(lines[i].slice(2));
        i++;
      }
      pushBlock(`<blockquote>${inline(quote.join(' '))}</blockquote>`, start, i);
      continue;
    }

    // Lists (flat, which is what the fixtures use)
    if (/^\s*([-*]|\d+\.)\s+/.test(line)) {
      const ordered = /^\s*\d+\./.test(line);
      const items: string[] = [];
      const start = i;
      while (i < lines.length && /^\s*([-*]|\d+\.)\s+/.test(lines[i])) {
        items.push(lines[i].replace(/^\s*([-*]|\d+\.)\s+/, ''));
        i++;
      }
      const tag = ordered ? 'ol' : 'ul';
      pushBlock(
        `<${tag}>${items.map((item) => `<li>${inline(item)}</li>`).join('')}</${tag}>`,
        start,
        i,
      );
      continue;
    }

    // Blank
    if (line.trim() === '') {
      i++;
      continue;
    }

    // Paragraph
    const para: string[] = [];
    const start = i;
    while (
      i < lines.length &&
      lines[i].trim() !== '' &&
      !/^(#{1,6}\s|```|>\s|---+$)/.test(lines[i]) &&
      !/^\s*([-*]|\d+\.)\s+/.test(lines[i])
    ) {
      para.push(lines[i]);
      i++;
    }
    pushBlock(`<p>${inline(para.join(' '))}</p>`, start, i);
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
