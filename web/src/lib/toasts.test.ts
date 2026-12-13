import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';

import { toasts } from './toasts.svelte';

describe('toast store', () => {
  beforeEach(() => {
    vi.useFakeTimers();
    toasts.clear();
  });

  afterEach(() => {
    toasts.clear();
    vi.useRealTimers();
  });

  it('adds success and error toasts with incrementing ids', () => {
    const first = toasts.success('Budget saved.');
    const second = toasts.error('Could not load budgets.');

    expect(toasts.items).toEqual([
      { id: first, kind: 'success', message: 'Budget saved.' },
      { id: second, kind: 'error', message: 'Could not load budgets.' },
    ]);
    expect(second).toBeGreaterThan(first);
  });

  it('auto-dismisses a success toast after four seconds', () => {
    toasts.success('Saved.');

    vi.advanceTimersByTime(3999);
    expect(toasts.items).toHaveLength(1);

    vi.advanceTimersByTime(1);
    expect(toasts.items).toHaveLength(0);
  });

  it('keeps an error toast longer', () => {
    toasts.error('Failed.');

    vi.advanceTimersByTime(4000);
    expect(toasts.items).toHaveLength(1);

    vi.advanceTimersByTime(4000);
    expect(toasts.items).toHaveLength(0);
  });

  it('dismisses manually and clears the pending timer', () => {
    const id = toasts.error('Failed.');

    toasts.dismiss(id);
    expect(toasts.items).toHaveLength(0);
    expect(() => vi.advanceTimersByTime(8000)).not.toThrow();
    expect(toasts.items).toHaveLength(0);
  });

  it('supports a zero duration that stays until closed', () => {
    const id = toasts.success('Sticky.', { durationMs: 0 });

    vi.advanceTimersByTime(60_000);
    expect(toasts.items).toHaveLength(1);

    toasts.dismiss(id);
    expect(toasts.items).toHaveLength(0);
  });

  it('clears every toast and timer', () => {
    toasts.success('One.');
    toasts.error('Two.');

    toasts.clear();

    expect(toasts.items).toHaveLength(0);
    vi.advanceTimersByTime(60_000);
    expect(toasts.items).toHaveLength(0);
  });
});
