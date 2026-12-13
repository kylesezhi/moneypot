import { render } from 'svelte/server';
import { describe, expect, it } from 'vitest';

import type { BudgetSummary } from '../types';
import BudgetCard from './BudgetCard.svelte';

function summary(overrides: Partial<BudgetSummary>): BudgetSummary {
  return {
    name: 'Groceries',
    max: 125000,
    currency: 'USD',
    currencyExponent: 2,
    spent: 108500,
    remaining: 16500,
    percentUsed: 87,
    entryCount: 5,
    overBudget: false,
    updatedAt: '2026-12-12T18:04:11Z',
    readOnly: false,
    warnings: [],
    etag: 'sha256:abc',
    ...overrides,
  };
}

function markup(budget: BudgetSummary): string {
  return render(BudgetCard, { props: { budget, onNavigate: () => {} } }).body;
}

describe('BudgetCard', () => {
  it('renders an under-budget USD card', () => {
    const body = markup(
      summary({
        name: 'Home Office',
        max: 80000,
        spent: 33600,
        remaining: 46400,
        percentUsed: 42,
        entryCount: 3,
      }),
    );

    expect(body).toContain('href="/b/Home%20Office"');
    expect(body).toContain('Home Office');
    expect(body).toContain('42% used');
    expect(body).toContain('$464.00 left');
    expect(body).toContain('$336.00 spent of $800.00');
    expect(body).toContain('3 items');
    expect(body).not.toContain('Exceeding by');
  });

  it('renders an over-budget USD card with the negative remaining amount', () => {
    const body = markup(
      summary({
        name: 'Dinner Party',
        spent: 133500,
        remaining: -8500,
        percentUsed: 107,
        overBudget: true,
      }),
    );

    expect(body).toContain('107% used');
    expect(body).toContain('-$85.00');
    expect(body).toContain('$1,335.00 spent of $1,250.00');
    expect(body).toContain('Exceeding by $85.00');
  });

  it('uses CLP grouping and exponents', () => {
    const body = markup(
      summary({
        name: 'Weekend Groceries',
        currency: 'CLP',
        currencyExponent: 0,
        max: 80000,
        spent: 91200,
        remaining: -11200,
        percentUsed: 114,
        entryCount: 2,
        overBudget: true,
      }),
    );

    expect(body).toContain('-CLP $11.200');
    expect(body).toContain('CLP $91.200 spent of CLP $80.000');
    expect(body).toContain('Exceeding by CLP $11.200');
    expect(body).toContain('2 items');
  });

  it('treats a net credit as more remaining than the limit', () => {
    const body = markup(
      summary({ spent: -5000, remaining: 130000, percentUsed: 0, entryCount: 1 }),
    );

    expect(body).toContain('$1,300.00 left');
    expect(body).toContain('-$50.00 spent of $1,250.00');
    expect(body).toContain('1 item');
    expect(body).not.toContain('1 items');
  });

  it('marks budgets with warnings as needing attention', () => {
    const body = markup(
      summary({ readOnly: true, warnings: [{ line: 4, message: 'invalid date' }] }),
    );

    expect(body).toContain('Needs attention');
  });
});
