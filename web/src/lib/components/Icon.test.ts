import { render } from 'svelte/server';
import { describe, expect, it } from 'vitest';

import Icon, { type IconName } from './Icon.svelte';

const names: IconName[] = ['add', 'close', 'tune', 'arrow_back', 'info', 'archive', 'delete'];

describe('Icon', () => {
  it.each(names)('renders an inline SVG for %s', (name) => {
    const { body } = render(Icon, { props: { name } });

    expect(body).toContain('<svg');
    expect(body).toContain('viewBox="0 0 24 24"');
    expect(body).toContain('aria-hidden="true"');
    expect(body).not.toContain('<span');
    expect(body).not.toContain('url(');
  });

  it('renders the requested sizes', () => {
    expect(render(Icon, { props: { name: 'add', size: 'sm' } }).body).toContain('h-4 w-4');
    expect(render(Icon, { props: { name: 'add', size: 'md' } }).body).toContain('h-5 w-5');
    expect(render(Icon, { props: { name: 'add', size: 'lg' } }).body).toContain('h-6 w-6');
  });

  it('exposes a label only when provided', () => {
    const decorative = render(Icon, { props: { name: 'info' } }).body;
    expect(decorative).toContain('aria-hidden="true"');
    expect(decorative).not.toContain('role="img"');

    const labelled = render(Icon, { props: { name: 'info', label: 'More information' } }).body;
    expect(labelled).toContain('role="img"');
    expect(labelled).toContain('aria-label="More information"');
    expect(labelled).not.toContain('aria-hidden');
  });

  it('applies extra classes', () => {
    const { body } = render(Icon, { props: { name: 'close', class: 'text-error' } });
    expect(body).toContain('text-error');
  });
});
