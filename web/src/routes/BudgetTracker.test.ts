// @vitest-environment jsdom

import { flushSync, mount, tick, unmount } from 'svelte';
import { afterEach, describe, expect, it, vi } from 'vitest';

import { ApiError, api } from '../lib/api';
import { todayIso } from '../lib/dates';
import { toasts } from '../lib/toasts.svelte';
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

function entryDetail(overrides: Partial<BudgetDetail> = {}): BudgetDetail {
  return detail({
    entryCount: 3,
    entries: [
      { index: 0, date: '2026-12-09', amount: -14500, note: 'Linen rentals' },
      { index: 1, date: '2026-12-12', amount: -34000, note: 'Florist deposit' },
      { index: 2, date: '2026-12-11', amount: -39000, note: 'Wine case' },
    ],
    ...overrides,
  });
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
  vi.useRealTimers();
  toasts.clear();
  document.body.innerHTML = '';
});

function setInput(id: string, value: string): void {
  const input = document.getElementById(id) as HTMLInputElement;
  input.value = value;
  input.dispatchEvent(new Event('input', { bubbles: true }));
}

function submitForm(): void {
  const form =
    document.querySelector<HTMLFormElement>('[role="dialog"] form') ??
    document.querySelector<HTMLFormElement>('form');
  form?.dispatchEvent(new Event('submit', { bubbles: true, cancelable: true }));
}

function openEditRow(note: string): void {
  const row = document.querySelector<HTMLButtonElement>(`[aria-label="Edit ${note}"]`);
  row?.click();
  flushSync();
}

function openDeleteRow(note: string): void {
  const row = document.querySelector<HTMLButtonElement>(`[aria-label="Remove ${note}"]`);
  row?.click();
  flushSync();
}

function dialogButton(label: string): HTMLButtonElement | undefined {
  return Array.from(document.querySelectorAll<HTMLButtonElement>('[role="dialog"] button')).find(
    (button) => button.textContent?.trim() === label,
  );
}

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
    expect(document.body.textContent).toContain('No expenses recorded yet');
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

  it('defaults the expense date to today and disables submit until valid', async () => {
    vi.useFakeTimers();
    vi.setSystemTime(new Date(2026, 11, 12, 9, 30));
    vi.spyOn(api, 'getBudget').mockResolvedValue(detail());
    const component = mountScreen();
    await settle();

    const date = document.getElementById('expense-date') as HTMLInputElement;
    expect(date.value).toBe('2026-12-12');

    const submit = document.querySelector('button[type="submit"]') as HTMLButtonElement;
    expect(submit.disabled).toBe(true);

    setInput('expense-description', 'Dinner menus');
    flushSync();
    expect(submit.disabled).toBe(true);

    setInput('expense-cost', '12.34');
    flushSync();
    expect(submit.disabled).toBe(false);

    unmount(component);
  });

  it('lists expenses newest first with stable tie order and signed amounts', async () => {
    vi.spyOn(api, 'getBudget').mockResolvedValue(
      detail({
        entryCount: 4,
        entries: [
          { index: 0, date: '2026-12-09', amount: -14500, note: 'Linen rentals' },
          { index: 1, date: '2026-12-12', amount: -25000, note: 'Live jazz trio' },
          { index: 2, date: '2026-12-12', amount: -34000, note: 'Florist deposit' },
          { index: 3, date: '2026-12-10', amount: 5000, note: 'Deposit refund' },
        ],
      }),
    );
    const component = mountScreen();
    await settle();

    const rows = Array.from(document.querySelectorAll<HTMLElement>('li [aria-label^="Edit "]')).map(
      (row) => row.getAttribute('aria-label'),
    );
    expect(rows).toEqual([
      'Edit Florist deposit',
      'Edit Live jazz trio',
      'Edit Deposit refund',
      'Edit Linen rentals',
    ]);

    const body = document.body.textContent ?? '';
    expect(body).toContain('4 items');
    expect(body).toContain('Dec 12, 2026');
    expect(body).toContain('-$340.00');
    expect(body).toContain('$50.00');
    unmount(component);
  });

  it('adds a USD expense as negative minor units and updates the detail', async () => {
    vi.spyOn(api, 'getBudget').mockResolvedValue(detail());
    const add = vi.spyOn(api, 'addEntry').mockResolvedValue(
      detail({
        spent: 109734,
        remaining: 15266,
        percentUsed: 88,
        entryCount: 5,
        entries: [{ index: 0, date: '2026-12-12', amount: -1234, note: 'Dinner menus' }],
      }),
    );
    const component = mountScreen();
    await settle();

    setInput('expense-description', 'Dinner menus');
    setInput('expense-cost', '12.34');
    flushSync();
    submitForm();
    await settle();

    expect(add).toHaveBeenCalledWith(
      'Dinner Party',
      { date: '2026-12-12', amount: -1234, note: 'Dinner menus' },
      'sha256:abc',
    );
    expect(document.body.textContent).toContain('$152.66 left');
    expect(document.body.textContent).toContain('88% used');
    expect((document.getElementById('expense-description') as HTMLInputElement).value).toBe('');
    unmount(component);
  });

  it('adds a CLP expense using zero-decimal input', async () => {
    vi.spyOn(api, 'getBudget').mockResolvedValue(
      detail({
        name: 'Patagonia Trip',
        currency: 'CLP',
        currencyExponent: 0,
        max: 600000,
        spent: 408000,
        remaining: 192000,
        percentUsed: 68,
      }),
    );
    const add = vi.spyOn(api, 'addEntry').mockResolvedValue(
      detail({
        name: 'Patagonia Trip',
        currency: 'CLP',
        currencyExponent: 0,
        max: 600000,
        spent: 409500,
        remaining: 190500,
        percentUsed: 68,
      }),
    );
    const component = mountScreen('Patagonia Trip');
    await settle();

    expect(document.body.textContent).toContain('CLP $');
    const costInput = document.getElementById('expense-cost') as HTMLInputElement;
    expect(costInput.getAttribute('inputmode')).toBe('decimal');

    setInput('expense-description', 'Ferry tickets');
    setInput('expense-cost', '1500');
    flushSync();
    submitForm();
    await settle();

    expect(add).toHaveBeenCalledWith(
      'Patagonia Trip',
      { date: todayIso(), amount: -1500, note: 'Ferry tickets' },
      'sha256:abc',
    );
    unmount(component);
  });

  it('shows an inline cost error for excess precision and sends nothing', async () => {
    vi.spyOn(api, 'getBudget').mockResolvedValue(detail());
    const add = vi.spyOn(api, 'addEntry');
    const component = mountScreen();
    await settle();

    setInput('expense-description', 'Coffee');
    setInput('expense-cost', '1.234');
    flushSync();
    submitForm();
    await settle();

    expect(document.body.textContent).toContain('at most 2 decimal places');
    expect(add).not.toHaveBeenCalled();
    unmount(component);
  });

  it('surfaces an API error without clearing the form', async () => {
    vi.spyOn(api, 'getBudget').mockResolvedValue(detail());
    vi.spyOn(api, 'addEntry').mockRejectedValue(
      new ApiError(400, { code: 'invalid', message: 'invalid entry' }),
    );
    const component = mountScreen();
    await settle();

    setInput('expense-description', 'Coffee');
    setInput('expense-cost', '3');
    flushSync();
    submitForm();
    await settle();

    expect(document.body.textContent).toContain('Could not add expense');
    expect(document.body.textContent).toContain('invalid entry');
    expect((document.getElementById('expense-description') as HTMLInputElement).value).toBe(
      'Coffee',
    );
    unmount(component);
  });

  it('reloads instead of overwriting after a stale add', async () => {
    const get = vi
      .spyOn(api, 'getBudget')
      .mockResolvedValueOnce(detail())
      .mockResolvedValueOnce(detail({ etag: 'sha256:def' }));
    vi.spyOn(api, 'addEntry').mockRejectedValue(
      new ApiError(409, { code: 'stale', message: 'file changed' }),
    );
    const component = mountScreen();
    await settle();

    setInput('expense-description', 'Coffee');
    setInput('expense-cost', '3');
    flushSync();
    submitForm();
    await settle();

    expect(get).toHaveBeenCalledTimes(2);
    expect(toasts.items.map((toast) => toast.message)).toContain(
      'This file changed on disk. Reloaded the latest version instead of overwriting it.',
    );
    expect((document.getElementById('expense-description') as HTMLInputElement).value).toBe(
      'Coffee',
    );
    expect((document.getElementById('expense-cost') as HTMLInputElement).value).toBe('3');
    unmount(component);
  });

  it('opens a prefilled edit modal and cancel sends nothing', async () => {
    vi.spyOn(api, 'getBudget').mockResolvedValue(entryDetail());
    const update = vi.spyOn(api, 'updateEntry');
    const component = mountScreen();
    await settle();

    openEditRow('Florist deposit');
    expect(document.getElementById('edit-note')).not.toBeNull();
    expect((document.getElementById('edit-note') as HTMLInputElement).value).toBe(
      'Florist deposit',
    );
    expect((document.getElementById('edit-date') as HTMLInputElement).value).toBe('2026-12-12');
    expect((document.getElementById('edit-amount') as HTMLInputElement).value).toBe('340.00');

    const cancel = Array.from(document.querySelectorAll('button')).find(
      (button) => button.textContent?.trim() === 'Cancel',
    );
    cancel?.click();
    await settle();

    expect(document.getElementById('edit-note')).toBeNull();
    expect(update).not.toHaveBeenCalled();
    unmount(component);
  });

  it('saves note, date, and amount together and updates the row', async () => {
    vi.spyOn(api, 'getBudget').mockResolvedValue(entryDetail());
    const update = vi.spyOn(api, 'updateEntry').mockResolvedValue(
      entryDetail({
        entries: [
          { index: 0, date: '2026-12-09', amount: -14500, note: 'Linen rentals' },
          { index: 1, date: '2026-12-13', amount: -35550, note: 'Flowers' },
        ],
      }),
    );
    const component = mountScreen();
    await settle();

    openEditRow('Florist deposit');
    setInput('edit-note', 'Flowers');
    setInput('edit-date', '2026-12-13');
    setInput('edit-amount', '355.50');
    flushSync();
    submitForm();
    await settle();

    expect(update).toHaveBeenCalledWith(
      'Dinner Party',
      1,
      { date: '2026-12-13', amount: -35550, note: 'Flowers' },
      'sha256:abc',
    );
    expect(document.getElementById('edit-note')).toBeNull();
    expect(document.body.textContent).toContain('Flowers');
    expect(document.body.textContent).toContain('Dec 13, 2026');
    expect(document.body.textContent).toContain('-$355.50');
    unmount(component);
  });

  it('preserves the original sign when editing a hand-added credit', async () => {
    vi.spyOn(api, 'getBudget').mockResolvedValue(
      entryDetail({
        entries: [{ index: 0, date: '2026-12-10', amount: 5000, note: 'Deposit refund' }],
      }),
    );
    const update = vi.spyOn(api, 'updateEntry').mockResolvedValue(entryDetail());
    const component = mountScreen();
    await settle();

    openEditRow('Deposit refund');
    expect((document.getElementById('edit-amount') as HTMLInputElement).value).toBe('50.00');
    setInput('edit-amount', '75');
    flushSync();
    submitForm();
    await settle();

    expect(update).toHaveBeenCalledWith(
      'Dinner Party',
      0,
      { date: '2026-12-10', amount: 7500, note: 'Deposit refund' },
      'sha256:abc',
    );
    unmount(component);
  });

  it('rejects an invalid edited amount without a request', async () => {
    vi.spyOn(api, 'getBudget').mockResolvedValue(entryDetail());
    const update = vi.spyOn(api, 'updateEntry');
    const component = mountScreen();
    await settle();

    openEditRow('Florist deposit');
    setInput('edit-amount', '0');
    flushSync();
    submitForm();
    await settle();

    expect(document.body.textContent).toContain('cost must be greater than zero');
    expect(update).not.toHaveBeenCalled();
    unmount(component);
  });

  it('keeps the edit modal open with a non-stale API error', async () => {
    vi.spyOn(api, 'getBudget').mockResolvedValue(entryDetail());
    vi.spyOn(api, 'updateEntry').mockRejectedValue(
      new ApiError(400, { code: 'invalid', message: 'invalid entry' }),
    );
    const component = mountScreen();
    await settle();

    openEditRow('Florist deposit');
    setInput('edit-note', 'Flowers');
    flushSync();
    submitForm();
    await settle();

    expect(document.getElementById('edit-note')).not.toBeNull();
    expect(document.body.textContent).toContain('Could not save expense');
    expect(document.body.textContent).toContain('invalid entry');
    unmount(component);
  });

  it('closes the edit modal and reloads after a stale edit', async () => {
    const get = vi
      .spyOn(api, 'getBudget')
      .mockResolvedValueOnce(entryDetail())
      .mockResolvedValueOnce(entryDetail({ etag: 'sha256:def' }));
    vi.spyOn(api, 'updateEntry').mockRejectedValue(
      new ApiError(409, { code: 'stale', message: 'file changed' }),
    );
    const component = mountScreen();
    await settle();

    openEditRow('Florist deposit');
    setInput('edit-note', 'Flowers');
    flushSync();
    submitForm();
    await settle();

    expect(get).toHaveBeenCalledTimes(2);
    expect(document.querySelector('[role="dialog"]')).toBeNull();
    expect(toasts.items.map((toast) => toast.message)).toContain(
      'This file changed on disk. Reloaded the latest version instead of overwriting it.',
    );
    unmount(component);
  });

  it('confirms deletion only after the dialog and cancel sends nothing', async () => {
    vi.spyOn(api, 'getBudget').mockResolvedValue(entryDetail());
    const remove = vi.spyOn(api, 'deleteEntry');
    const component = mountScreen();
    await settle();

    openDeleteRow('Florist deposit');
    expect(document.body.textContent).toContain('Delete expense?');
    expect(document.body.textContent).toContain('Remove "Florist deposit" ($340.00)');

    dialogButton('Cancel')?.click();
    await settle();

    expect(document.querySelector('[role="dialog"]')).toBeNull();
    expect(remove).not.toHaveBeenCalled();
    unmount(component);
  });

  it.each([
    ['Linen rentals', 0],
    ['Florist deposit', 1],
    ['Wine case', 2],
  ])('deletes %s by its file-order index', async (note, index) => {
    vi.spyOn(api, 'getBudget').mockResolvedValue(entryDetail());
    const remove = vi.spyOn(api, 'deleteEntry').mockResolvedValue();
    const component = mountScreen();
    await settle();

    openDeleteRow(note);
    dialogButton('Delete')?.click();
    await settle();

    expect(remove).toHaveBeenCalledWith('Dinner Party', index, 'sha256:abc');
    expect(document.querySelector('[role="dialog"]')).toBeNull();
    unmount(component);
  });

  it('reloads the detail after deleting', async () => {
    const get = vi
      .spyOn(api, 'getBudget')
      .mockResolvedValueOnce(entryDetail())
      .mockResolvedValueOnce(
        entryDetail({
          entries: [{ index: 0, date: '2026-12-09', amount: -14500, note: 'Linen rentals' }],
        }),
      );
    vi.spyOn(api, 'deleteEntry').mockResolvedValue();
    const component = mountScreen();
    await settle();

    openDeleteRow('Florist deposit');
    dialogButton('Delete')?.click();
    await settle();

    expect(get).toHaveBeenCalledTimes(2);
    expect(document.body.textContent).not.toContain('Florist deposit');
    expect(document.body.textContent).toContain('Linen rentals');
    unmount(component);
  });

  it('shows a delete error and keeps the dialog open', async () => {
    vi.spyOn(api, 'getBudget').mockResolvedValue(entryDetail());
    vi.spyOn(api, 'deleteEntry').mockRejectedValue(
      new ApiError(400, { code: 'invalid', message: 'invalid entry' }),
    );
    const component = mountScreen();
    await settle();

    openDeleteRow('Florist deposit');
    dialogButton('Delete')?.click();
    await settle();

    expect(document.querySelector('[role="dialog"]')).not.toBeNull();
    expect(document.body.textContent).toContain('Could not delete expense');
    expect(document.body.textContent).toContain('invalid entry');
    unmount(component);
  });

  it('closes the delete dialog and reloads after a stale delete', async () => {
    const get = vi
      .spyOn(api, 'getBudget')
      .mockResolvedValueOnce(entryDetail())
      .mockResolvedValueOnce(entryDetail({ etag: 'sha256:def' }));
    vi.spyOn(api, 'deleteEntry').mockRejectedValue(
      new ApiError(409, { code: 'stale', message: 'file changed' }),
    );
    const component = mountScreen();
    await settle();

    openDeleteRow('Florist deposit');
    dialogButton('Delete')?.click();
    await settle();

    expect(get).toHaveBeenCalledTimes(2);
    expect(document.querySelector('[role="dialog"]')).toBeNull();
    expect(toasts.items.map((toast) => toast.message)).toContain(
      'This file changed on disk. Reloaded the latest version instead of overwriting it.',
    );
    unmount(component);
  });

  it('disables content editing for read-only budgets and restores it when fixed', async () => {
    const get = vi.spyOn(api, 'getBudget').mockResolvedValue(
      entryDetail({
        readOnly: true,
        warnings: [{ line: 1, message: 'missing max header' }],
      }),
    );
    const first = mountScreen();
    await settle();

    expect(document.body.textContent).toContain('This budget needs attention');
    expect(document.body.textContent).toContain('Line 1: missing max header');
    expect(document.body.textContent).toContain('Editing is disabled until the file is fixed.');
    expect((document.getElementById('expense-description') as HTMLInputElement).disabled).toBe(
      true,
    );
    expect((document.getElementById('expense-cost') as HTMLInputElement).disabled).toBe(true);
    expect((document.querySelector('button[type="submit"]') as HTMLButtonElement).disabled).toBe(
      true,
    );
    expect(
      document.querySelector<HTMLButtonElement>('[aria-label="Edit Florist deposit"]')?.disabled,
    ).toBe(true);
    expect(
      document.querySelector<HTMLButtonElement>('[aria-label="Remove Florist deposit"]')?.disabled,
    ).toBe(true);
    unmount(first);

    get.mockResolvedValue(entryDetail());
    const second = mountScreen();
    await settle();

    expect(document.body.textContent).not.toContain('This budget needs attention');
    expect((document.getElementById('expense-description') as HTMLInputElement).disabled).toBe(
      false,
    );
    expect(
      document.querySelector<HTMLButtonElement>('[aria-label="Edit Florist deposit"]')?.disabled,
    ).toBe(false);
    unmount(second);
  });

  it('explains a read-only file even without per-line warnings', async () => {
    vi.spyOn(api, 'getBudget').mockResolvedValue(entryDetail({ readOnly: true }));
    const component = mountScreen();
    await settle();

    expect(document.body.textContent).toContain('This budget is read-only');
    expect(document.body.textContent).toContain('Fix it by hand, then reload.');
    unmount(component);
  });
});
