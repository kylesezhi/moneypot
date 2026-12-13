import { render } from 'svelte/server';
import { describe, expect, it } from 'vitest';

import CurrencyToggle from './CurrencyToggle.svelte';

describe('CurrencyToggle', () => {
  it('marks the selected currency and exposes both options', () => {
    const { body } = render(CurrencyToggle, { props: { value: 'USD' } });

    expect(body).toContain('role="group"');
    expect(body).toContain('aria-label="Budget currency"');
    expect(body).toContain('USD ($)');
    expect(body).toContain('CLP ($)');

    const usd = body.slice(0, body.indexOf('CLP ($)'));
    expect(usd).toContain('aria-pressed="true"');
    expect(usd).toContain('bg-primary');
  });

  it('switches the active styling with the value', () => {
    const { body } = render(CurrencyToggle, { props: { value: 'CLP' } });
    const clpLabel = body.indexOf('CLP ($)');
    const clp = body.slice(body.lastIndexOf('<button', clpLabel));

    expect(clp).toContain('aria-pressed="true"');
    expect(clp).toContain('bg-primary');
    expect(body).toContain('min-h-11');
  });

  it('supports the disabled state', () => {
    const { body } = render(CurrencyToggle, { props: { value: 'USD', disabled: true } });

    expect(body.match(/<button[^>]*\bdisabled\b/g)?.length).toBe(2);
    expect(body).toContain('disabled:opacity-50');
  });
});
