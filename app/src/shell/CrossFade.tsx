import { useEffect, useRef, useState, type ReactNode } from 'react';
import { prefersReducedMotion, tokens } from '../theme/tokens';

interface CrossFadeProps {
  token: string;
  children: ReactNode;
  className?: string;
  durationMs?: number;
}

interface Layer {
  seq: number;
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

  useEffect(() => {
    if (topVisible) return;
    const frame = requestAnimationFrame(() => {
      requestAnimationFrame(() => setTopVisible(true));
    });
    return () => cancelAnimationFrame(frame);
  }, [topVisible, state.top.seq]);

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
