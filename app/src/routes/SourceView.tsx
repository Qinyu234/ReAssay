import { useEffect, useState } from 'react';
import { useGateway } from '../state/gateway';
import { GatewayError } from '../gateway/errors';
import { RenderedMarkdown } from './ide/RenderedMarkdown';

export function SourceView({
  snapId,
  path,
  mode = 'source',
}: {
  snapId: string;
  path: string;
  mode?: 'source' | 'rendered';
}) {
  const gateway = useGateway();
  const [text, setText] = useState<string>('');
  const [error, setError] = useState<string | null>(null);
  const [loading, setLoading] = useState(true);

  useEffect(() => {
    if (!snapId || !path) {
      setText('');
      setLoading(false);
      return;
    }
    let cancelled = false;
    setLoading(true);
    setError(null);
    gateway
      .fs_cat({ path, base_snap_id: snapId })
      .then((res) => {
        if (cancelled) return;
        setText(decodeBase64(res.content_base64));
        setLoading(false);
      })
      .catch((err: unknown) => {
        if (cancelled) return;
        setError(messageOf(err));
        setLoading(false);
      });
    return () => {
      cancelled = true;
    };
  }, [gateway, snapId, path]);

  if (!path) return <div className="empty">Select a file to read.</div>;
  if (loading) return <div className="empty">Loading...</div>;
  if (error) return <div className="error-text">{error}</div>;

  if (mode === 'rendered') {
    return (
      <div className="source-view rendered-view" tabIndex={0}>
        <RenderedMarkdown text={text} />
      </div>
    );
  }

  const lines = text.split('\n');
  return (
    <div className="source-view" tabIndex={0}>
      {lines.map((line, i) => (
        <div className="source-line" key={i}>
          <span className="source-gutter">{i + 1}</span>
          <span className="source-text">{line.length ? line : ' '}</span>
        </div>
      ))}
    </div>
  );
}

function decodeBase64(b64: string): string {
  const binary = atob(b64);
  const bytes = new Uint8Array(binary.length);
  for (let i = 0; i < binary.length; i++) bytes[i] = binary.charCodeAt(i);
  return new TextDecoder().decode(bytes);
}

function messageOf(err: unknown): string {
  if (err instanceof GatewayError) return err.humanMessage;
  if (err instanceof Error) return err.message;
  return 'unknown error';
}
