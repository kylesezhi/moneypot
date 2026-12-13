import { render } from 'svelte/server';
import { describe, expect, it, vi } from 'vitest';

import ErrorBanner from './ErrorBanner.svelte';

describe('ErrorBanner', () => {
  it('renders an alert with the default title and message', () => {
    const { body } = render(ErrorBanner, {
      props: { message: 'Could not reach the server.' },
    });

    expect(body).toContain('role="alert"');
    expect(body).toContain('Something went wrong');
    expect(body).toContain('Could not reach the server.');
    expect(body).not.toContain('Try again');
  });

  it('renders a retry action when a handler is supplied', () => {
    const { body } = render(ErrorBanner, {
      props: {
        message: 'Load failed.',
        title: 'Could not load budgets',
        retryLabel: 'Reload',
        onRetry: vi.fn(),
      },
    });

    expect(body).toContain('Could not load budgets');
    expect(body).toContain('Reload');
    expect(body).toContain('min-h-11');
  });
});
