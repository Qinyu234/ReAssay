/**
 * `SourceView` — CodeMirror 6, read-only, at a snapshot pin
 * (`frontend.md` §4.1; `docs/ui_design.md` §5.5).
 *
 * Anti-flash: the theme is a **static EditorView.theme extension** built from the
 * token module before the instance exists, and the container is already
 * `bg.base` via `.cm-host` in the stylesheet. So there is no default-white
 * editor frame between mount and first paint, including after a theme toggle.
 *
 * Reads are windowed (`fs_sed_r`, 2000 lines). A file longer than the window
 * says so and offers the next window rather than silently truncating.
 */

import { EditorState, type Extension } from '@codemirror/state';
import {
  EditorView,
  lineNumbers,
  highlightActiveLineGutter,
  highlightActiveLine,
  keymap,
} from '@codemirror/view';
import { defaultKeymap } from '@codemirror/commands';
import { markdown } from '@codemirror/lang-markdown';
import { javascript } from '@codemirror/lang-javascript';
import { rust } from '@codemirror/lang-rust';
import { HighlightStyle, syntaxHighlighting, bracketMatching } from '@codemirror/language';
import { tags } from '@lezer/highlight';
import { forwardRef, useEffect, useImperativeHandle, useMemo, useRef, useState } from 'react';
import { tokens, tokenSets, currentMode } from '../../theme/tokens';
import { absoluteLogicalLine, localLogicalLine } from './lineBridge';

const WINDOW = 2000;

function languageFor(path: string): Extension[] {
  if (/\.(md|markdown)$/i.test(path)) return [markdown()];
  if (/\.(ts|tsx|js|jsx|mjs|cjs|json)$/i.test(path))
    return [javascript({ typescript: true, jsx: /x$/.test(path) })];
  if (/\.rs$/i.test(path)) return [rust()];
  return [];
}

/**
 * The editor theme, derived from tokens. Rebuilt when the theme mode changes so
 * a toggle is a re-theme, never a white frame.
 */
function buildTheme(mode: 'dark' | 'light'): Extension {
  const t = tokenSets[mode];
  return [
    EditorView.theme(
      {
        '&': {
          backgroundColor: t.bg.base,
          color: t.fg.secondary,
          fontSize: '12.5px',
          height: '100%',
        },
        '.cm-content': {
          fontFamily: tokens.font.mono,
          caretColor: t.accent,
          padding: '8px 0',
        },
        '.cm-scroller': {
          fontFamily: tokens.font.mono,
          lineHeight: '1.55',
          overflow: 'auto',
        },
        '.cm-gutters': {
          backgroundColor: t.bg.base,
          color: t.diff.lineNumber,
          border: 'none',
          borderRight: `1px solid ${t.bg.raised}`,
          fontFamily: tokens.font.mono,
          fontSize: '11px',
        },
        '.cm-activeLine': { backgroundColor: 'transparent' },
        '.cm-activeLineGutter': { backgroundColor: t.bg.raised, color: t.fg.muted },
        '.cm-cursor': { borderLeftColor: t.accent },
        '&.cm-focused': { outline: 'none' },
        '.cm-selectionBackground, ::selection': { backgroundColor: `${t.accent}30` },
        '.cm-content ::selection': { backgroundColor: `${t.accent}38` },
      },
      { dark: mode === 'dark' },
    ),
    syntaxHighlighting(
      HighlightStyle.define([
        { tag: tags.comment, color: t.fg.faint, fontStyle: 'italic' },
        { tag: tags.keyword, color: t.accent },
        { tag: [tags.string, tags.special(tags.string)], color: t.tier.write },
        { tag: [tags.number, tags.bool, tags.null], color: t.status.warn },
        {
          tag: [tags.function(tags.variableName), tags.function(tags.propertyName)],
          color: t.status.ok,
        },
        { tag: [tags.typeName, tags.className], color: t.lanes[3] },
        { tag: [tags.propertyName, tags.attributeName], color: t.fg.secondary },
        { tag: tags.operator, color: t.fg.muted },
        { tag: [tags.meta, tags.processingInstruction], color: t.fg.faint },
        { tag: tags.heading, color: t.fg.primary, fontWeight: '600' },
        { tag: tags.link, color: t.accent, textDecoration: 'underline' },
        { tag: tags.invalid, color: t.status.err },
      ]),
    ),
    bracketMatching(),
    highlightActiveLine(),
    highlightActiveLineGutter(),
  ];
}

export interface SourceViewProps {
  /** File content for the current window. */
  content: string;
  path: string;
  /** 1-based first line of `content` in the whole file. */
  startLine: number;
  totalLines: number;
  /** Fetches the next window when the reader asks for it. */
  onLoadMore?: () => void;
  /** Highlighted line ranges (from `eh.diff`), 1-based. */
  addedLines?: number[];
  removedAt?: number[];
  /** Absolute logical line to scroll into view (Source ↔ Rendered bridge). */
  focusLine?: number | null;
}

export interface SourceViewHandle {
  /** Absolute logical line at the top of the visible Source viewport. */
  getTopLogicalLine: () => number | null;
}

export const SourceView = forwardRef<SourceViewHandle, SourceViewProps>(function SourceView(
  { content, path, startLine, totalLines, onLoadMore, addedLines, focusLine = null },
  ref,
) {
  const hostRef = useRef<HTMLDivElement | null>(null);
  const viewRef = useRef<EditorView | null>(null);
  const startLineRef = useRef(startLine);
  startLineRef.current = startLine;
  const [mode, setMode] = useState<'dark' | 'light'>(() => currentMode());

  // Follow the app theme so an open editor re-themes instead of going white.
  useEffect(() => {
    const observer = new MutationObserver(() => setMode(currentMode()));
    observer.observe(document.documentElement, {
      attributes: true,
      attributeFilter: ['data-theme'],
    });
    return () => observer.disconnect();
  }, []);

  const extensions = useMemo<Extension[]>(() => {
    const theme = buildTheme(mode);
    return [
      lineNumbers(),
      ...languageFor(path),
      EditorState.readOnly.of(true),
      EditorView.editable.of(false),
      ...(Array.isArray(theme) ? theme : [theme]),
      keymap.of(defaultKeymap),
      EditorView.lineWrapping,
    ];
  }, [path, mode]);

  // Create once; replace the doc on content/path changes without remounting.
  useEffect(() => {
    if (!hostRef.current) return;
    const view = new EditorView({
      state: EditorState.create({ doc: content, extensions }),
      parent: hostRef.current,
    });
    viewRef.current = view;
    return () => {
      view.destroy();
      viewRef.current = null;
    };
    // Intentionally not re-creating on `content`: handled below.
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, [extensions]);

  useEffect(() => {
    const view = viewRef.current;
    if (!view) return;
    const current = view.state.doc.toString();
    if (current !== content) {
      view.dispatch({
        changes: { from: 0, to: current.length, insert: content },
        scrollIntoView: false,
      });
    }
  }, [content]);

  useEffect(() => {
    const view = viewRef.current;
    if (!view || focusLine == null) return;
    const local = localLogicalLine(startLine, focusLine);
    if (local < 1 || local > view.state.doc.lines) return;
    const line = view.state.doc.line(local);
    view.dispatch({
      effects: EditorView.scrollIntoView(line.from, { y: 'start' }),
    });
  }, [focusLine, startLine, content]);

  useImperativeHandle(ref, () => ({
    getTopLogicalLine: () => {
      const view = viewRef.current;
      if (!view) return null;
      const block = view.lineBlockAtHeight(view.scrollDOM.scrollTop);
      const local = view.state.doc.lineAt(block.from).number;
      return absoluteLogicalLine(startLineRef.current, local);
    },
  }));

  const truncated = totalLines > startLine + WINDOW - 1;
  const shown = startLine + content.split('\n').length - 1;

  return (
    <div style={{ display: 'flex', flexDirection: 'column', height: '100%', minHeight: 0 }}>
      {/* The container is themed by static CSS before the editor exists (§5.5). */}
      <div className="cm-host" ref={hostRef} style={{ flex: 1, minHeight: 0 }} />
      <div className="panel__footer" style={{ display: 'flex', gap: 'var(--sp-8)' }}>
        <span title="LogicalLineSpan (1..N on \\n)">
          lines {startLine}–{shown} of {totalLines}
        </span>
        <span className="dim">·</span>
        <span>{addedLines?.length ?? 0} changed here</span>
        {truncated ? (
          <button
            className="btn btn--sm btn--ghost"
            style={{ marginLeft: 'auto' }}
            onClick={onLoadMore}
            title="Read window capped at 2000 lines; page rather than load all"
          >
            <span className="codicon codicon-arrow-down" aria-hidden /> next 2000 lines
          </button>
        ) : null}
      </div>
    </div>
  );
});
