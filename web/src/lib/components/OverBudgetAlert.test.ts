import { render } from 'svelte/server';
import { describe, expect, it } from 'vitest';

import OverBudgetAlert from './OverBudgetAlert.svelte';

describe('OverBudgetAlert', () => {
  it('formats a USD overage with the exceeding copy', () => {
    const { body } = render(OverBudgetAlert, {
      props: { amount: 8500, currency: 'USD' },
    });

    expect(body).toContain('role="alert"');
    expect(body).toContain('Exceeding by $85.00');
    expect(body).toContain('Keep adding expenses below.');
  });

  it('formats a CLP overage', () => {
    const { body } = render(OverBudgetAlert, {
      props: { amount: 11200, currency: 'CLP' },
    });

    expect(body).toContain('Exceeding by CLP $11.200');
  });

  it('treats a signed overage as a magnitude', () => {
    const { body } = render(OverBudgetAlert, {
      props: { amount: -8500, currency: 'USD' },
    });
    expect(body).toContain('Exceeding by $85.00');
  });
});
