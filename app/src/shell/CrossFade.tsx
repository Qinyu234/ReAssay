/**
 * Cross-fade primitive (`docs/ui_design.md` §5.2, §5.3).
 *
 * Rule: **never unmount to blank**. When `token` changes the outgoing content
 * stays mounted and fully painted underneath while the incoming content mounts at
 * opacity 0 and fades in. Only after the fade does the outgoing layer unmount.
 *
 * Two things are load-bearing here:
 *
 *  1. **`children` must never be an effect dependency.** JSX creates a fresh
 *     element object on every render, so depending on it produces an infinite
 *     re-render loop. The live node is read from a ref; effects key only on the
 *     `token` string.
 *  2. **At most two layers exist.** A rapid second swap replaces the outgoing
 *     layer rather than stacking, so two layers can never both sit at opacity 1
 *     (which reads as duplicated, overlapping text).
 */

import { useEffect, useRef, useState, type ReactNode } from 'react';
import { prefersReducedMotion, tokens } from '../theme/tokens';

interface CrossFadeProps {
  /** Identity of the incoming content. A change triggers the fade. */
  token: string;
  children: ReactNode;
  className?: string;
  durationMs?: number;
}

interface Layer {
  /** Monotonic identity, never reused, so React never sees duplicate keys. */
  seq: number;
  /** Frozen node for an outgoing layer; the live node for the top layer. */
  node: ReactNode;
}

interface LayerState {
  top: Layer;
  outgoing: Layer | null;
}

export function CrossFade({ token, children, className, durationMs }: CrossFadeProps) {
  const duration = durationMs ?? tokens.motion.panel;
  const nextSeq = useRef(1);
  const liveNode = useRef<ReactNode>(children);
  const trackedToken = useRef(token);

  const [state, setState] = useState<LayerState>(() => ({
    top: { seq: 0, node: children },
    outgoing: null,
  }));
  const [topVisible, setTopVisible] = useState(true);

  // Always keep the live node current; the top layer renders from this ref, so
  // ordinary re-renders update in place with no state churn.
  liveNode.current = children;

  useEffect(() => {
    if (trackedToken.current === token) return;
    trackedToken.current = token;

    if (prefersReducedMotion()) {
      setTopVisible(true);
      setState((prev) => ({
        top: { seq: nextSeq.current++, node: prev.top.node },
        outgoing: null,
      }));
      return;
    }

    setTopVisible(false);
    setState((prev) => ({
      top: { seq: nextSeq.current++, node: prev.top.node },
      outgoing: prev.top,
    }));
  }, [token]);

  // Flip the new top layer to opacity 1 two frames later, so the browser commits
  // the 0-opacity paint first and the transition is not skipped.
  useEffect(() => {
    if (topVisible) return;
    const frame = requestAnimationFrame(() => {
      requestAnimationFrame(() => setTopVisible(true));
    });
    return () => cancelAnimationFrame(frame);
  }, [topVisible, state.top.seq]);

  // Retire the outgoing layer once the fade has had time to finish. Runs on every
  // change, so an interrupted fade still resolves and nothing accumulates.
  useEffect(() => {
    if (!state.outgoing) return;
    const timer = window.setTimeout(() => {
      setState((prev) => (prev.outgoing ? { ...prev, outgoing: null } : prev));
    }, duration);
    return () => window.clearTimeout(timer);
  }, [state.outgoing, duration]);

  return (
    <div className={`crossfade${className ? ' ' + className : ''}`}>
      {state.outgoing ? (
        <div
          key={`out-${state.outgoing.seq}`}
          className="crossfade__layer crossfade__layer--out"
          aria-hidden
          style={{ transitionDuration: `${duration}ms`, opacity: 0, zIndex: 0 }}
        >
          {state.outgoing.node}
        </div>
      ) : null}
      <div
        key={`in-${state.top.seq}`}
        className="crossfade__layer crossfade__layer--in"
        style={{
          transitionDuration: `${duration}ms`,
          opacity: topVisible ? 1 : 0,
          zIndex: 1,
        }}
      >
        {liveNode.current}
      </div>
    </div>
  );
}
