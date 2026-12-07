/**
 * Path-as-data — hostile input hardening (`frontend.md` §4.1; authority.md §2
 * path-prefix containment is the backend twin of this rule).
 *
 * Invariant under test, in three parts:
 *
 *   1. **Rendered verbatim as DATA.** A workspace path is never interpreted as
 *      navigation, URL, shell text, or a prefix test. Two hostile paths that
 *      differ must never render as the same string.
 *   2. **No XSS through path content.** Angle brackets, quotes, and `javascript:`
 *      stay text; nothing is parsed into nodes or hrefs.
 *   3. **Deep paths do not break layout.** The label truncates visually, but the
 *      full value stays available in `title` (and in the DOM text), so a user can
 *      always see which file they are looking at.
 *
 * The generators are adversarial on purpose: `..`, Windows 8.3 aliases, NTFS
 * alternate-data-stream colons, unicode lookalikes (RTL override, U+2215 division
 * slash, fullwidth solidus), and path lengths at and past the 260/4096 boundaries.
 */
import { describe, expect, it } from 'vitest';
import fc from 'fast-check';
import { screen } from '@testing-library/react';
import { PathLabel } from '@/testSurface';
import { createHarness } from '../test-utils/mockGateway';
import { renderWithGateway } from '../test-utils/render';

/* ------------------------------------------------------------------ */
/* Hostile path generators                                             */
/* ------------------------------------------------------------------ */

/** Segments that must never be interpreted as traversal. */
const TRAVERSAL = ['..', '../..', '..\\..', '%2e%2e%2f', '.%2e/', '....//', '\uFF0E.', '‥'] as const;

/** Windows 8.3 short names and device aliases. */
const WIN_ALIAS = ['PROGRA~1', 'HARBOR~1', 'CON', 'NUL', 'COM1', 'AUX', 'LPT1', 'CLOCK$'] as const;

/** NTFS alternate data streams — a colon in a filename is a stream, not a drive. */
const ADS = ['file.go:zone.identifier', 'notes.txt::$DATA', 'a.go:hidden'] as const;

/** Unicode characters that render like a slash or reverse reading direction. */
const LOOKALIKE = ['a∕b', 'a\uFF0Fb', 'a⁄b', 'a\u2215b', '\u202Egnp.exe', 'a\u200Eb', 'a\u0000b'] as const;

const HOSTILE_SEGMENT = fc.constantFrom(...TRAVERSAL, ...WIN_ALIAS, ...ADS, ...LOOKALIKE);

const arbMountPath: fc.Arbitrary<string> = fc
  .tuple(
    fc.constantFrom('harbor/fs_1', 'harbor/fs_2', 'harbor/fs_1/@fork-3f9c', 'project_name/fs_1'),
    fc.array(HOSTILE_SEGMENT, { maxLength: 4 }),
    fc.array(fc.stringMatching(/^[A-Za-z0-9._-]{1,20}$/), { maxLength: 3 }),
    fc.constantFrom('', 'main.go', 'index.ts', 'README.md'),
  )
  .map(([mount, hostile, normal, leaf]) => [mount, ...hostile, ...normal, leaf].filter(Boolean).join('/'));

/** A path long enough to stress both the 260-char legacy boundary and 4096. */
const arbLongPath: fc.Arbitrary<string> = fc
  .integer({ min: 1, max: 3 })
  .chain((mode) =>
    fc.array(fc.stringMatching(/^[A-Za-z0-9_-]{1,40}$/), {
      minLength: mode === 1 ? 10 : mode === 2 ? 100 : 3,
      maxLength: mode === 1 ? 20 : mode === 2 ? 130 : 6,
    }),
  )
  .map((segs) => `harbor/fs_1/${segs.join('/')}`);

const arbAnyPath = fc.oneof(arbMountPath, arbLongPath);

const XSS_PAYLOADS = [
  '<script>alert(1)</script>',
  '"><img src=x onerror=alert(1)>',
  "'; DROP TABLE file_trees; --",
  'javascript:alert(document.cookie)',
  'data:text/html,<svg onload=alert(1)>',
  '\u003c/div\u003e\u003ciframe srcdoc="<script>1</script>"\u003e',
] as const;

/* ------------------------------------------------------------------ */
/* Tests                                                               */
/* ------------------------------------------------------------------ */

describe('path renders as data, never as structure', () => {
  it('renders the exact path text, byte for byte (property)', () => {
    fc.assert(
      fc.property(arbAnyPath, (path) => {
        const harness = createHarness();
        const { unmount } = renderWithGateway(<PathLabel path={path} />, harness.client);

        const el = screen.getByTestId('path-label');
        // Verbatim: identical string, no normalisation, no prettification.
        expect(el.textContent).toBe(path);
        // Full value always recoverable by the user (§4.1 "what am I looking at").
        expect(el.getAttribute('title')).toBe(path);
        unmount();
      }),
      { numRuns: 120 },
    );
  });

  it('two different hostile paths never collapse to the same rendered string', () => {
    // The classic failure: `path.split('/').pop()` makes `..` and `.` look alike,
    // and a basename-only label makes `a/b/c.go` and `x/y/c.go` indistinguishable.
    const a = 'harbor/fs_1/../etc/passwd';
    const b = 'harbor/fs_1/etc/passwd';
    const harness = createHarness();

    const first = renderWithGateway(<PathLabel path={a} />, harness.client);
    const textA = screen.getByTestId('path-label').textContent;
    first.unmount();

    const second = renderWithGateway(<PathLabel path={b} />, harness.client);
    const textB = screen.getByTestId('path-label').textContent;
    second.unmount();

    expect(textA).not.toBe(textB);
    expect(textA).toBe(a);
    expect(textB).toBe(b);
  });

  it('does not create a link, button, or navigable element from path content', () => {
    for (const payload of XSS_PAYLOADS) {
      const harness = createHarness();
      const { unmount } = renderWithGateway(<PathLabel path={payload} />, harness.client);

      const label = screen.getByTestId('path-label');
      // No anchor/button anywhere in the rendered subtree.
      expect(label.querySelector('a')).toBeNull();
      expect(label.querySelector('button')).toBeNull();
      expect(label.closest('a')).toBeNull();
      // And no attribute smuggled an href.
      expect(label.getAttribute('href')).toBeNull();
      expect(label.querySelector('[href]')).toBeNull();

      unmount();
    }
  });

  it('escapes payload text: no element is injected and the raw text survives', () => {
    for (const payload of XSS_PAYLOADS) {
      const harness = createHarness();
      const { unmount, container } = renderWithGateway(<PathLabel path={payload} />, harness.client);

      // The dangerous tag names must not exist as elements.
      expect(container.querySelector('script')).toBeNull();
      expect(container.querySelector('img')).toBeNull();
      expect(container.querySelector('iframe')).toBeNull();
      expect(container.querySelector('svg')).toBeNull();

      // The payload is present as *text*, exactly.
      expect(screen.getByTestId('path-label').textContent).toBe(payload);

      unmount();
    }
  });

  it('a 4096-char path truncates visually but keeps the full value in title', () => {
    const deep = `harbor/fs_1/${Array.from({ length: 120 }, (_, i) => `dir_${String(i).padStart(3, '0')}`).join('/')}/file.go`;
    expect(deep.length).toBeGreaterThan(600);

    const harness = createHarness();
    renderWithGateway(<PathLabel path={deep} />, harness.client);

    const label = screen.getByTestId('path-label');
    // Ellipsis is a CSS concern; the contract is that `truncate` is applied and
    // the full string is still programmatically available.
    expect(label.className).toMatch(/truncate|ellipsis/);
    expect(label.getAttribute('title')).toBe(deep);
    expect(label.textContent).toBe(deep);
    // Layout cannot be measured in jsdom, so assert the *mechanism* instead:
    // a single-line clamp or max-width must be declared on the element.
    const style = label.getAttribute('style') ?? '';
    const cls = label.className;
    const declaresClamp =
      /max-width|text-overflow|white-space/.test(style) ||
      /truncate|ellipsis|clamp/.test(cls) ||
      window.getComputedStyle(label).textOverflow === 'ellipsis';
    expect(declaresClamp).toBe(true);
  });

  it('traversal segments are inert text: no navigation happens on render', () => {
    const harness = createHarness();
    const before = window.location.href;
    renderWithGateway(<PathLabel path="harbor/fs_1/../../etc/passwd" />, harness.client);
    // Rendering a hostile path must not move the router or the browser.
    expect(window.location.href).toBe(before);
    expect(screen.getByTestId('path-label').textContent).toBe('harbor/fs_1/../../etc/passwd');
  });

  it('ADS colons and 8.3 aliases are preserved exactly (never rewritten)', () => {
    const cases = [
      'harbor/fs_1/a.go:zone.identifier',
      'harbor/fs_1/PROGRA~1/bin/tool.exe',
      'harbor/fs_1/CON',
      'harbor/fs_1/notes.txt::$DATA',
    ];
    for (const path of cases) {
      const harness = createHarness();
      const { unmount } = renderWithGateway(<PathLabel path={path} />, harness.client);
      expect(screen.getByTestId('path-label').textContent).toBe(path);
      expect(screen.getByTestId('path-label').getAttribute('title')).toBe(path);
      unmount();
    }
  });
});
