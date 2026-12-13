import { createRawSnippet } from 'svelte';
import { render } from 'svelte/server';
import { describe, expect, it } from 'vitest';

import Button from './Button.svelte';

const children = createRawSnippet(() => ({
  render: () => '<span>Save budget</span>',
}));

describe('Button', () => {
  it('renders a primary button with a 44px target', () => {
    const { body } = render(Button, { props: { children } });

    expect(body).toContain('<button');
    expect(body).toContain('type="button"');
    expect(body).toContain('bg-primary');
    expect(body).toContain('min-h-11');
    expect(body).toContain('rounded-full');
    expect(body).toContain('Save budget');
  });

  it.each([
    ['primary', 'bg-primary'],
    ['secondary', 'bg-secondary-container'],
    ['danger', 'bg-error'],
  ] as const)('renders the %s variant', (variant, expected) => {
    const { body } = render(Button, { props: { variant, children } });
    expect(body).toContain(expected);
  });

  it('renders disabled state and passes through attributes', () => {
    const { body } = render(Button, {
      props: {
        children,
        disabled: true,
        type: 'submit',
        class: 'w-full',
        'aria-label': 'Save the budget',
      },
    });

    expect(body).toContain('disabled');
    expect(body).toContain('disabled:opacity-50');
    expect(body).toContain('type="submit"');
    expect(body).toContain('w-full');
    expect(body).toContain('aria-label="Save the budget"');
  });
});
