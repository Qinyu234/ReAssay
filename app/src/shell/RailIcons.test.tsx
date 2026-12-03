import { describe, expect, it } from 'vitest';
import { RailIcon } from './RailIcons';

describe('RailIcon', () => {
  it('renders a custom aria-hidden svg glyph at the requested size', () => {
    const icon = RailIcon({ name: 'workflow', size: 20 });

    expect(icon).toMatchObject({
      type: 'svg',
      props: {
        width: 20,
        height: 20,
        'aria-hidden': true,
        viewBox: '0 0 20 20',
      },
    });
  });
});
