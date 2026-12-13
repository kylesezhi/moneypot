// @vitest-environment jsdom

import { flushSync, mount, tick, unmount } from 'svelte';
import { afterEach, describe, expect, it, vi } from 'vitest';

import { ApiError, api } from '../lib/api';
import type { BudgetDetail } from '../lib/types';
import BudgetTracker from './BudgetTracker.svelte';

function detail(overrides: Partial<BudgetDetail> = {}): BudgetDetail {
  return {
    name: 'Dinner Party',
    max: 125000,
    currency: 'USD',
    currencyExponent: 2,
    spent: 108500,
    remaining: 16500,
    percentUsed: 87,
    entryCount: 4,
    overBudget: false,
    updatedAt: '2026-12-12T18:04:11Z',
    readOnly: false,
    warnings: [],
    etag: 'sha256:abc',
    entries: [],
    ...overrides,
  };
}

async function settle(): Promise<void> {
  await tick();
  await tick();
  flushSync();
}

function mountScreen(name = 'Dinner Party') {
  return mount(BudgetTracker, {
    target: document.body,
    props: { name, onNavigate: () => {} },
  });
}

afterEach(() => {
  vi.restoreAllMocks();
  document.body.innerHTML = '';
});

describe('BudgetTracker', () => {
  it('shows a loading status while the detail request is pending', () => {
    vi.spyOn(api, 'getBudget').mockReturnValue(new Promise(() => {}));
    const component = mountScreen();
    flushSync();

    expect(document.body.textContent).toContain('Loading budget…');
    unmount(component);
  });

  it('renders the clean hero meter', async () => {
    vi.spyOn(api, 'getBudget').mockResolvedValue(detail());
    const component = mountScreen();
    await settle();

    expect(document.body.textContent).toContain('$165.00 left');
    expect(document.body.textContent).toContain('87% used');
    expect(document.body.textContent).toContain('$1,085.00 spent of $1,250.00');
    expect(document.body.textContent).not.toContain('Exceeding by');
    unmount(component);
  });

  it('renders an over-budget hero and alert', async () => {
    vi.spyOn(api, 'getBudget').mockResolvedValue(
      detail({
        spent: 133500,
        remaining: -8500,
        percentUsed: 107,
        overBudget: true,
        currency: 'USD',
      }),
    );
    const component = mountScreen();
    await settle();

    expect(document.body.textContent).toContain('-$85.00');
    expect(document.body.textContent).toContain('107% used');
    expect(document.body.textContent).toContain('Exceeding by $85.00');
    unmount(component);
  });

  it('renders CLP values and warnings', async () => {
    vi.spyOn(api, 'getBudget').mockResolvedValue(
      detail({
        currency: 'CLP',
        currencyExponent: 0,
        max: 80000,
        spent: 91200,
        remaining: -11200,
        percentUsed: 114,
        overBudget: true,
        readOnly: true,
        warnings: [
          { line: 1, message: 'missing max header' },
          { line: 4, message: 'invalid date' },
        ],
      }),
    );
    const component = mountScreen('Weekend Groceries');
    await settle();

    expect(document.body.textContent).toContain('-CLP $11.200');
    expect(document.body.textContent).toContain('Exceeding by CLP $11.200');
    expect(document.body.textContent).toContain('This budget needs attention');
    expect(document.body.textContent).toContain('Line 1: missing max header');
    expect(document.body.textContent).toContain('Line 4: invalid date');
    unmount(component);
  });

  it('shows a budget-not-found state for 404s', async () => {
    vi.spyOn(api, 'getBudget').mockRejectedValue(
      new ApiError(404, { code: 'not_found', message: 'budget not found' }),
    );
    const component = mountScreen('Missing');
    await settle();

    expect(document.body.textContent).toContain('Budget not found');
    expect(document.body.textContent).toContain('Missing');
    expect(document.querySelector('a[href="/"]')).not.toBeNull();
    unmount(component);
  });

  it('shows an unreachable error with retry', async () => {
    const get = vi
      .spyOn(api, 'getBudget')
      .mockRejectedValueOnce(new Error('offline'))
      .mockResolvedValueOnce(detail());
    const component = mountScreen();
    await settle();

    expect(document.body.textContent).toContain('Could not reach the server');
    const retry = Array.from(document.querySelectorAll('button')).find((button) =>
      button.textContent?.includes('Try again'),
    );
    retry?.click();
    await settle();

    expect(document.body.textContent).toContain('$165.00 left');
    expect(get).toHaveBeenCalledTimes(2);
    unmount(component);
  });
});
