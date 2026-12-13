import { createRawSnippet } from 'svelte';
import { render } from 'svelte/server';
import { describe, expect, it } from 'vitest';

import Banner from './Banner.svelte';

const children = createRawSnippet(() => ({
  render: () => '<p>Banner message</p>',
}));

describe('Banner', () => {
  it('renders a warning banner with an icon and title', () => {
    const { body } = render(Banner, {
      props: { tone: 'warning', title: 'Needs attention', children },
    });

    expect(body).toContain('Needs attention');
    expect(body).toContain('Banner message');
    expect(body).toContain('bg-surface-container-high');
    expect(body).toContain('<svg');
    expect(body).not.toContain('role="alert"');
  });

  it('renders an error banner as an alert', () => {
    const { body } = render(Banner, {
      props: { tone: 'error', title: 'Failed', children },
    });

    expect(body).toContain('role="alert"');
    expect(body).toContain('bg-error-container');
    expect(body).toContain('text-on-error-container');
  });

  it('renders info tone and extra classes', () => {
    const { body } = render(Banner, {
      props: { tone: 'info', class: 'mt-lg', children },
    });

    expect(body).toContain('bg-surface-container-low');
    expect(body).toContain('mt-lg');
  });
});
