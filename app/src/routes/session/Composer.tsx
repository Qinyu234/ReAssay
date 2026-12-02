/**
 * Composer (`frontend.md` §4.2, §8).
 *
 * Appends one `user` turn to the active context stream. It deliberately does not
 * offer `/compact`: that is observed in the transcript as a divider, never
 * invoked from here, because compaction is a gateway flow with its own phases.
 */

import { useState } from 'react';
import { css } from '../../theme/css';

export function Composer({
  onSend,
  followLive,
  disabled,
}: {
  onSend: (text: string) => Promise<void>;
  followLive: boolean;
  disabled: boolean;
}) {
  const [text, setText] = useState('');
  const [sending, setSending] = useState(false);

  const submit = async () => {
    if (!text.trim() || sending || disabled) return;
    setSending(true);
    try {
      await onSend(text.trim());
      setText('');
    } finally {
      setSending(false);
    }
  };

  return (
    <div className="composer">
      <textarea
        className="composer__input"
        value={text}
        onChange={(event) => setText(event.target.value)}
        placeholder={
          disabled
            ? 'WaitingHuman — resolve the approval above before sending'
            : 'Append a user turn to this context stream…'
        }
        disabled={disabled}
        rows={2}
        onKeyDown={(event) => {
          if (event.key === 'Enter' && (event.metaKey || event.ctrlKey)) {
            event.preventDefault();
            void submit();
          }
        }}
      />
      <div className="composer__bar mono">
        <span className="dim">/compact is observed, never invoked here</span>
        <span className="dim">·</span>
        <span style={{ color: followLive ? css.statusOk : css.statusWarn }}>
          {followLive ? 'follow live' : 'detached'}
        </span>
        <button
          className="btn btn--sm"
          style={{ marginLeft: 'auto' }}
          onClick={() => void submit()}
          disabled={disabled || sending || !text.trim()}
        >
          {sending ? 'appending…' : 'Append'}
          <kbd>⌘↵</kbd>
        </button>
      </div>
    </div>
  );
}
