// @vitest-environment jsdom

import { flushSync, mount, tick, unmount } from 'svelte';
import { afterEach, describe, expect, it, vi } from 'vitest';

import { api } from '../lib/api';
import { ApiError } from '../lib/api';
import { toasts } from '../lib/toasts.svelte';
import type { BudgetDetail, BudgetSummary } from '../lib/types';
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

const detail: BudgetDetail = {
  ...summary,
  name: 'Dinner Party',
  entries: [],
};

const editDetail: BudgetDetail = {
  ...summary,
  name: 'Dinner Party',
  max: 125000,
  entries: [],
};

async function settle(): Promise<void> {
  await tick();
  await tick();
  flushSync();
}

function mountCreate(onNavigate: (path: string) => void = () => {}) {
  return mount(BudgetSetup, {
    target: document.body,
    props: { mode: 'create', onNavigate },
  });
}

function mountEdit(name: string, onNavigate: (path: string) => void = () => {}) {
  return mount(BudgetSetup, {
    target: document.body,
    props: { mode: 'edit', name, onNavigate },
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

function clickButton(label: string, root: ParentNode = document): void {
  const button = Array.from(root.querySelectorAll('button')).find(
    (candidate) => candidate.textContent?.trim() === label,
  );
  button?.click();
  flushSync();
}

afterEach(() => {
  vi.restoreAllMocks();
  toasts.clear();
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

  it('creates a USD budget with a trimmed name and opens the tracker', async () => {
    vi.spyOn(api, 'listBudgets').mockResolvedValue([]);
    const create = vi.spyOn(api, 'createBudget').mockResolvedValue(detail);
    const onNavigate = vi.fn();
    const component = mountCreate(onNavigate);
    await settle();

    setInput('setup-name', '  Dinner Party ');
    setInput('setup-limit', '1250.00');
    flushSync();
    submitForm();
    await settle();

    expect(create).toHaveBeenCalledWith({
      name: 'Dinner Party',
      max: 125000,
      currency: 'USD',
    });
    expect(onNavigate).toHaveBeenCalledWith('/b/Dinner%20Party');
    unmount(component);
  });

  it('creates a CLP budget with whole-unit minor amounts', async () => {
    vi.spyOn(api, 'listBudgets').mockResolvedValue([]);
    const create = vi.spyOn(api, 'createBudget').mockResolvedValue({
      ...detail,
      name: 'Patagonia Trip',
      currency: 'CLP',
      currencyExponent: 0,
      max: 600000,
      remaining: 600000,
      entries: [],
    });
    const onNavigate = vi.fn();
    const component = mountCreate(onNavigate);
    await settle();

    const clp = Array.from(document.querySelectorAll('button')).find((button) =>
      button.textContent?.includes('CLP'),
    );
    clp?.click();
    await settle();

    setInput('setup-name', 'Patagonia Trip');
    setInput('setup-limit', '600000');
    flushSync();
    submitForm();
    await settle();

    expect(create).toHaveBeenCalledWith({
      name: 'Patagonia Trip',
      max: 600000,
      currency: 'CLP',
    });
    expect(onNavigate).toHaveBeenCalledWith('/b/Patagonia%20Trip');
    unmount(component);
  });

  it('surfaces a duplicate 409 inline and keeps the form state', async () => {
    vi.spyOn(api, 'listBudgets').mockResolvedValue([]);
    vi.spyOn(api, 'createBudget').mockRejectedValue(
      new ApiError(409, { code: 'conflict', message: 'budget already exists' }),
    );
    const onNavigate = vi.fn();
    const component = mountCreate(onNavigate);
    await settle();

    setInput('setup-name', 'Groceries');
    setInput('setup-limit', '25');
    flushSync();
    submitForm();
    await settle();

    expect(document.body.textContent).toContain('A budget with this name already exists.');
    expect((document.getElementById('setup-name') as HTMLInputElement).value).toBe('Groceries');
    expect((document.getElementById('setup-limit') as HTMLInputElement).value).toBe('25');
    expect(onNavigate).not.toHaveBeenCalled();
    unmount(component);
  });

  it('shows an API error without losing form state', async () => {
    vi.spyOn(api, 'listBudgets').mockResolvedValue([]);
    vi.spyOn(api, 'createBudget').mockRejectedValue(
      new ApiError(500, { code: 'internal', message: 'disk full' }),
    );
    const component = mountCreate();
    await settle();

    setInput('setup-name', 'Groceries');
    setInput('setup-limit', '25');
    flushSync();
    submitForm();
    await settle();

    expect(document.body.textContent).toContain('Could not create budget');
    expect(document.body.textContent).toContain('disk full');
    expect((document.getElementById('setup-name') as HTMLInputElement).value).toBe('Groceries');
    unmount(component);
  });
});

describe('BudgetSetup edit', () => {
  function prepare(detailOverride: Partial<BudgetDetail> = {}, names: string[] = []) {
    vi.spyOn(api, 'listBudgets').mockResolvedValue(
      names.map((budgetName) => ({ ...summary, name: budgetName })),
    );
    vi.spyOn(api, 'getBudget').mockResolvedValue({ ...editDetail, ...detailOverride });
  }

  it('preloads the name, currency, and limit with a locked currency', async () => {
    prepare();
    const component = mountEdit('Dinner Party');
    await settle();

    expect(document.body.textContent).toContain('Edit budget');
    expect(document.body.textContent).toContain('Currency is fixed after creation.');
    expect((document.getElementById('setup-name') as HTMLInputElement).value).toBe('Dinner Party');
    expect((document.getElementById('setup-limit') as HTMLInputElement).value).toBe('1250.00');
    const usd = Array.from(document.querySelectorAll('button')).find((button) =>
      button.textContent?.includes('USD'),
    ) as HTMLButtonElement;
    expect(usd.getAttribute('aria-pressed')).toBe('true');
    expect(usd.disabled).toBe(true);
    unmount(component);
  });

  it('updates only the limit when the name is unchanged', async () => {
    prepare();
    const update = vi.spyOn(api, 'updateBudget').mockResolvedValue(editDetail);
    const onNavigate = vi.fn();
    const component = mountEdit('Dinner Party', onNavigate);
    await settle();

    setInput('setup-limit', '1500');
    flushSync();
    submitForm();
    await settle();

    expect(update).toHaveBeenCalledWith('Dinner Party', { max: 150000 }, 'sha256:abc');
    expect(onNavigate).toHaveBeenCalledWith('/b/Dinner%20Party');
    unmount(component);
  });

  it('reloads the latest limit after a stale update', async () => {
    prepare();
    const get = vi
      .spyOn(api, 'getBudget')
      .mockResolvedValueOnce(editDetail)
      .mockResolvedValueOnce({ ...editDetail, max: 130000, remaining: 21500, etag: 'sha256:def' });
    vi.spyOn(api, 'updateBudget').mockRejectedValue(
      new ApiError(409, { code: 'stale', message: 'file changed' }),
    );
    const onNavigate = vi.fn();
    const component = mountEdit('Dinner Party', onNavigate);
    await settle();

    setInput('setup-limit', '1500');
    flushSync();
    submitForm();
    await settle();

    expect(get).toHaveBeenCalledTimes(2);
    expect(toasts.items.map((toast) => toast.message)).toContain(
      'This file changed on disk. Reloaded the latest version instead of overwriting it.',
    );
    expect((document.getElementById('setup-limit') as HTMLInputElement).value).toBe('1300.00');
    expect(onNavigate).not.toHaveBeenCalled();
    unmount(component);
  });

  it('renames without sending a max change', async () => {
    prepare();
    const update = vi.spyOn(api, 'updateBudget').mockResolvedValue({ ...editDetail, name: 'Food' });
    const onNavigate = vi.fn();
    const component = mountEdit('Dinner Party', onNavigate);
    await settle();

    setInput('setup-name', 'Food');
    flushSync();
    submitForm();
    await settle();

    expect(update).toHaveBeenCalledWith('Dinner Party', { newName: 'Food' }, 'sha256:abc');
    expect(onNavigate).toHaveBeenCalledWith('/b/Food');
    unmount(component);
  });

  it('combines a rename and a limit change', async () => {
    prepare();
    const update = vi
      .spyOn(api, 'updateBudget')
      .mockResolvedValue({ ...editDetail, name: 'Food', max: 150000, remaining: 41500 });
    const onNavigate = vi.fn();
    const component = mountEdit('Dinner Party', onNavigate);
    await settle();

    setInput('setup-name', 'Food');
    setInput('setup-limit', '1500');
    flushSync();
    submitForm();
    await settle();

    expect(update).toHaveBeenCalledWith(
      'Dinner Party',
      { newName: 'Food', max: 150000 },
      'sha256:abc',
    );
    expect(onNavigate).toHaveBeenCalledWith('/b/Food');
    unmount(component);
  });

  it('supports a case-only rename', async () => {
    prepare();
    const update = vi
      .spyOn(api, 'updateBudget')
      .mockResolvedValue({ ...editDetail, name: 'dinner party' });
    const onNavigate = vi.fn();
    const component = mountEdit('Dinner Party', onNavigate);
    await settle();

    setInput('setup-name', 'dinner party');
    flushSync();
    submitForm();
    await settle();

    expect(update).toHaveBeenCalledWith('Dinner Party', { newName: 'dinner party' }, 'sha256:abc');
    expect(onNavigate).toHaveBeenCalledWith('/b/dinner%20party');
    unmount(component);
  });

  it('rejects a duplicate name before sending', async () => {
    prepare({}, ['Groceries']);
    const update = vi.spyOn(api, 'updateBudget');
    const component = mountEdit('Dinner Party');
    await settle();

    setInput('setup-name', 'groceries');
    flushSync();
    submitForm();
    await settle();

    expect(document.body.textContent).toContain('A budget with this name already exists.');
    expect(update).not.toHaveBeenCalled();
    unmount(component);
  });

  it('allows rename but not a limit change for read-only budgets', async () => {
    prepare({
      readOnly: true,
      warnings: [{ line: 1, message: 'missing max header' }],
    });
    const update = vi.spyOn(api, 'updateBudget').mockResolvedValue({ ...editDetail, name: 'Food' });
    const component = mountEdit('Dinner Party');
    await settle();

    expect((document.getElementById('setup-limit') as HTMLInputElement).disabled).toBe(true);
    expect(document.body.textContent).toContain('You can still rename or archive this budget.');

    setInput('setup-name', 'Food');
    flushSync();
    submitForm();
    await settle();

    expect(update).toHaveBeenCalledWith('Dinner Party', { newName: 'Food' }, 'sha256:abc');
    unmount(component);
  });

  it('archives after confirmation and returns home', async () => {
    prepare();
    const archive = vi.spyOn(api, 'archiveBudget').mockResolvedValue();
    const onNavigate = vi.fn();
    const component = mountEdit('Dinner Party', onNavigate);
    await settle();

    clickButton('Archive budget');
    expect(document.querySelector('[role="dialog"]')).not.toBeNull();
    clickButton('Archive', document.querySelector('[role="dialog"]') as HTMLElement);
    await settle();

    expect(archive).toHaveBeenCalledWith('Dinner Party', 'sha256:abc');
    expect(onNavigate).toHaveBeenCalledWith('/');
    unmount(component);
  });

  it('cancels archiving without a request', async () => {
    prepare();
    const archive = vi.spyOn(api, 'archiveBudget');
    const component = mountEdit('Dinner Party');
    await settle();

    clickButton('Archive budget');
    clickButton('Cancel', document.querySelector('[role="dialog"]') as HTMLElement);
    await settle();

    expect(archive).not.toHaveBeenCalled();
    expect(document.querySelector('[role="dialog"]')).toBeNull();
    unmount(component);
  });

  it('reloads and keeps the archive dialog open on a stale error', async () => {
    prepare();
    const get = vi
      .spyOn(api, 'getBudget')
      .mockResolvedValueOnce(editDetail)
      .mockResolvedValueOnce({ ...editDetail, etag: 'sha256:def' });
    vi.spyOn(api, 'archiveBudget').mockRejectedValue(
      new ApiError(409, { code: 'stale', message: 'file changed' }),
    );
    const onNavigate = vi.fn();
    const component = mountEdit('Dinner Party', onNavigate);
    await settle();

    clickButton('Archive budget');
    clickButton('Archive', document.querySelector('[role="dialog"]') as HTMLElement);
    await settle();

    expect(get).toHaveBeenCalledTimes(2);
    expect(document.querySelector('[role="dialog"]')).not.toBeNull();
    expect(toasts.items.map((toast) => toast.message)).toContain(
      'This file changed on disk. Reloaded the latest version instead of overwriting it.',
    );
    expect(onNavigate).not.toHaveBeenCalled();
    unmount(component);
  });

  it('returns home when the budget was already archived elsewhere', async () => {
    prepare();
    vi.spyOn(api, 'archiveBudget').mockRejectedValue(
      new ApiError(404, { code: 'not_found', message: 'budget not found' }),
    );
    const onNavigate = vi.fn();
    const component = mountEdit('Dinner Party', onNavigate);
    await settle();

    clickButton('Archive budget');
    clickButton('Archive', document.querySelector('[role="dialog"]') as HTMLElement);
    await settle();

    expect(onNavigate).toHaveBeenCalledWith('/');
    unmount(component);
  });

  it('shows a budget-not-found state for a missing edit target', async () => {
    vi.spyOn(api, 'listBudgets').mockResolvedValue([]);
    vi.spyOn(api, 'getBudget').mockRejectedValue(
      new ApiError(404, { code: 'not_found', message: 'budget not found' }),
    );
    const component = mountEdit('Missing');
    await settle();

    expect(document.body.textContent).toContain('Budget not found');
    expect(document.body.textContent).toContain('Missing');
    expect(document.querySelector<HTMLAnchorElement>('a[href="/"]')).not.toBeNull();
    unmount(component);
  });

  it('retries a failed detail load', async () => {
    vi.spyOn(api, 'listBudgets').mockResolvedValue([]);
    const get = vi
      .spyOn(api, 'getBudget')
      .mockRejectedValueOnce(new Error('offline'))
      .mockResolvedValueOnce(editDetail);
    const component = mountEdit('Dinner Party');
    await settle();

    expect(document.body.textContent).toContain('Could not reach the server');
    clickButton('Try again');
    await settle();

    expect(get).toHaveBeenCalledTimes(2);
    expect((document.getElementById('setup-name') as HTMLInputElement).value).toBe('Dinner Party');
    unmount(component);
  });
});
