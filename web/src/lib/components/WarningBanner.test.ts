import { render } from 'svelte/server';
import { describe, expect, it } from 'vitest';

import WarningBanner from './WarningBanner.svelte';

describe('WarningBanner', () => {
  it('renders file-fix guidance and each warning line', () => {
    const { body } = render(WarningBanner, {
      props: {
        warnings: [
          { line: 7, message: 'invalid date' },
          { line: 9, message: 'unknown header key "ideal"' },
        ],
      },
    });

    expect(body).toContain('This budget needs attention');
    expect(body).toContain('Fix it by hand, then reload.');
    expect(body).toContain('Line 7: invalid date');
    expect(body).toContain('Line 9: unknown header key "ideal"');
    expect(body).toContain('bg-surface-container-high');
  });

  it('renders with an empty warning list without crashing', () => {
    const { body } = render(WarningBanner, { props: { warnings: [] } });
    expect(body).toContain('This budget needs attention');
  });
});
