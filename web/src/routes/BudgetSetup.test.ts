// @vitest-environment jsdom

import { flushSync, mount, tick, unmount } from 'svelte';
import { afterEach, describe, expect, it, vi } from 'vitest';

import { api } from '../lib/api';
import type { BudgetSummary } from '../lib/types';
import BudgetSetup from './BudgetSetup.svelte';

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

function mountCreate() {
  return mount(BudgetSetup, {
    target: document.body,
    props: { mode: 'create', onNavigate: () => {} },
  });
}

function setInput(id: string, value: string): void {
  const input = document.getElementById(id) as HTMLInputElement;
  input.value = value;
  input.dispatchEvent(new Event('input', { bubbles: true }));
}

function submitForm(): void {
  const form = document.querySelector('form') as HTMLFormElement;
  form.dispatchEvent(new Event('submit', { bubbles: true, cancelable: true }));
}

afterEach(() => {
  vi.restoreAllMocks();
  document.body.innerHTML = '';
});

describe('BudgetSetup create', () => {
  it('renders the create form with the soft-limit note', async () => {
    vi.spyOn(api, 'listBudgets').mockResolvedValue([]);
    const component = mountCreate();
    await settle();

    expect(document.getElementById('setup-name')).not.toBeNull();
    expect(document.getElementById('setup-limit')).not.toBeNull();
    expect(document.body.textContent).toContain('Budget currency');
    expect(document.body.textContent).toContain('Soft limit tracking');
    expect(document.body.textContent).toContain('Save budget');
    expect(document.body.textContent).toContain('Up to 2 decimal places');
    unmount(component);
  });

  it('shows inline errors for empty fields', async () => {
    vi.spyOn(api, 'listBudgets').mockResolvedValue([]);
    const component = mountCreate();
    await settle();

    submitForm();
    await settle();

    expect(document.body.textContent).toContain('Enter a budget name.');
    expect(document.body.textContent).toContain('Enter a limit.');
    unmount(component);
  });

  it('rejects invalid names and zero limits', async () => {
    vi.spyOn(api, 'listBudgets').mockResolvedValue([]);
    const component = mountCreate();
    await settle();

    setInput('setup-name', 'a/b');
    setInput('setup-limit', '0');
    flushSync();
    submitForm();
    await settle();

    expect(document.body.textContent).toContain('Names cannot contain slashes.');
    expect(document.body.textContent).toContain('Limit must be greater than zero.');
    unmount(component);
  });

  it('rejects a duplicate name case-insensitively', async () => {
    vi.spyOn(api, 'listBudgets').mockResolvedValue([summary]);
    const component = mountCreate();
    await settle();

    setInput('setup-name', '  groceries ');
    setInput('setup-limit', '25');
    flushSync();
    submitForm();
    await settle();

    expect(document.body.textContent).toContain('A budget with this name already exists.');
    unmount(component);
  });

  it('switches the limit prefix, hint, and exponent with the currency', async () => {
    vi.spyOn(api, 'listBudgets').mockResolvedValue([]);
    const component = mountCreate();
    await settle();

    const clp = Array.from(document.querySelectorAll('button')).find((button) =>
      button.textContent?.includes('CLP'),
    );
    clp?.click();
    await settle();

    expect(document.body.textContent).toContain('CLP $');
    expect(document.body.textContent).toContain('Whole units only');

    setInput('setup-name', 'Patagonia Trip');
    setInput('setup-limit', '1.5');
    flushSync();
    submitForm();
    await settle();

    expect(document.body.textContent).toContain('at most 0 decimal places');
    unmount(component);
  });
});
