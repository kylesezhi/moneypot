// @vitest-environment jsdom

import { flushSync, mount, tick, unmount } from 'svelte';
import { afterEach, describe, expect, it, vi } from 'vitest';

import { api } from '../lib/api';
import type { BudgetSummary } from '../lib/types';
import AllBudgets from './AllBudgets.svelte';

const summary: BudgetSummary = {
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
};

async function settle(): Promise<void> {
  await tick();
  await tick();
  flushSync();
}

function mountScreen(options: { onCountChange?: (count: number) => void } = {}) {
  return mount(AllBudgets, {
    target: document.body,
    props: { onNavigate: () => {}, onCountChange: options.onCountChange },
  });
}

afterEach(() => {
  vi.restoreAllMocks();
  document.body.innerHTML = '';
});

describe('AllBudgets', () => {
  it('shows a loading status before the first response', async () => {
    vi.spyOn(api, 'listBudgets').mockReturnValue(new Promise(() => {}));
    const component = mountScreen();
    flushSync();

    expect(document.body.textContent).toContain('Loading budgets…');
    unmount(component);
  });

  it('renders the empty state for zero budgets', async () => {
    vi.spyOn(api, 'listBudgets').mockResolvedValue([]);
    const component = mountScreen();
    await settle();

    expect(document.body.textContent).toContain('No budgets yet');
    expect(document.querySelector('a[href="/new"]')).not.toBeNull();
    unmount(component);
  });

  it('renders fetched budgets', async () => {
    vi.spyOn(api, 'listBudgets').mockResolvedValue([summary]);
    const onCountChange = vi.fn();
    const component = mountScreen({ onCountChange });
    await settle();

    expect(document.body.textContent).toContain('Groceries');
    expect(document.body.textContent).toContain('87% used');
    expect(onCountChange).toHaveBeenLastCalledWith(1);
    unmount(component);
  });

  it('shows an error state with a retry action', async () => {
    const list = vi
      .spyOn(api, 'listBudgets')
      .mockRejectedValueOnce(new Error('offline'))
      .mockResolvedValueOnce([]);
    const component = mountScreen();
    await settle();

    expect(document.body.textContent).toContain('Could not reach the server');
    const retry = Array.from(document.querySelectorAll('button')).find((button) =>
      button.textContent?.includes('Try again'),
    );
    expect(retry).not.toBeUndefined();

    retry?.click();
    await settle();
    expect(document.body.textContent).toContain('No budgets yet');
    expect(list).toHaveBeenCalledTimes(2);

    unmount(component);
  });
});
