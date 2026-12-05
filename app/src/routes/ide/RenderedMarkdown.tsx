import type { ReactNode } from 'react';

export function RenderedMarkdown({ text }: { text: string }) {
  const blocks: ReactNode[] = [];
  let code: string[] | null = null;
  let list: string[] = [];

  const flushList = () => {
    if (list.length === 0) return;
    const items = list;
    list = [];
    blocks.push(
      <ul key={`list-${blocks.length}`} className="md-list">
        {items.map((item, index) => (
          <li key={index}>{item}</li>
        ))}
      </ul>,
    );
  };

  const flushCode = () => {
    if (code === null) return;
    const body = code.join('\n');
    code = null;
    blocks.push(
      <pre key={`code-${blocks.length}`} className="md-code">
        <code>{body}</code>
      </pre>,
    );
  };

  for (const line of text.split('\n')) {
    if (line.startsWith('```')) {
      flushList();
      if (code === null) code = [];
      else flushCode();
      continue;
    }
    if (code !== null) {
      code.push(line);
      continue;
    }
    const heading = /^(#{1,6})\s+(.*)$/.exec(line);
    const item = /^\s*[-*]\s+(.*)$/.exec(line);
    if (heading) {
      flushList();
      const level = Math.min(6, heading[1].length);
      const Tag = `h${level}` as 'h1' | 'h2' | 'h3' | 'h4' | 'h5' | 'h6';
      blocks.push(
        <Tag key={`h-${blocks.length}`} className={`md-heading md-heading--${level}`}>
          {heading[2]}
        </Tag>,
      );
    } else if (item) {
      list.push(item[1]);
    } else if (/^\s*---\s*$/.test(line)) {
      flushList();
      blocks.push(<hr key={`hr-${blocks.length}`} className="md-rule" />);
    } else if (line.trim() === '') {
      flushList();
    } else if (line.startsWith('> ')) {
      flushList();
      blocks.push(
        <blockquote key={`quote-${blocks.length}`} className="md-quote">
          {line.slice(2)}
        </blockquote>,
      );
    } else {
      flushList();
      blocks.push(
        <p key={`p-${blocks.length}`} className="md-paragraph">
          {line}
        </p>,
      );
    }
  }
  flushList();
  flushCode();

  return <div className="rendered-markdown">{blocks}</div>;
}
