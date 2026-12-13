import { createRawSnippet } from 'svelte';
import { render } from 'svelte/server';
import { describe, expect, it } from 'vitest';

import AppShell from './AppShell.svelte';

const children = createRawSnippet(() => ({
  render: () => '<p id="page-content">Page content</p>',
}));

describe('AppShell', () => {
  it('renders a centered mobile column with the content slot', () => {
    const { body } = render(AppShell, { props: { children } });

    expect(body).toContain('max-w-md');
    expect(body).toContain('min-h-dvh');
    expect(body).toContain('safe-area-inset-top');
    expect(body).toContain('safe-area-inset-bottom');
    expect(body).toContain('id="page-content"');
    expect(body).not.toContain('<header');
  });

  it('renders the top bar slot when supplied', () => {
    const topbar = createRawSnippet(() => ({
      render: () => '<h1>Budgets</h1>',
    }));

    const { body } = render(AppShell, { props: { topbar, children } });

    expect(body).toContain('<header');
    expect(body).toContain('<h1>Budgets</h1>');
    expect(body).toContain('id="page-content"');
  });
});
