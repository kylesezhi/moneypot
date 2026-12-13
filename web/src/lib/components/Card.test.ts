import { createRawSnippet } from 'svelte';
import { render } from 'svelte/server';
import { describe, expect, it } from 'vitest';

import Card from './Card.svelte';

const children = createRawSnippet(() => ({
  render: () => '<p>Card content</p>',
}));

describe('Card', () => {
  it('renders an elevated surface by default', () => {
    const { body } = render(Card, { props: { children } });

    expect(body).toContain('<article');
    expect(body).toContain('rounded-xl');
    expect(body).toContain('bg-surface-container-lowest');
    expect(body).toContain('p-xl');
    expect(body).toContain('Card content');
  });

  it('renders filled and error tones with padding overrides', () => {
    const filled = render(Card, { props: { children, tone: 'filled', padding: 'md' } }).body;
    expect(filled).toContain('bg-surface-container-low');
    expect(filled).toContain('p-md');

    const error = render(Card, { props: { children, tone: 'error', padding: 'none' } }).body;
    expect(error).toContain('bg-error-container');
    expect(error).toContain('text-on-error-container');
    expect(error).not.toContain('p-md');
  });

  it('accepts additional classes', () => {
    const { body } = render(Card, { props: { children, class: 'flex flex-col gap-lg' } });
    expect(body).toContain('flex flex-col gap-lg');
  });
});
