// @vitest-environment jsdom

import { flushSync, mount, tick, unmount } from 'svelte';
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';

import App from './App.svelte';
import { api } from './lib/api';

async function renderAt(path: string) {
  window.history.replaceState(null, '', path);
  const component = mount(App, { target: document.body });
  flushSync();
  await settle();
  return component;
}

async function settle(): Promise<void> {
  await tick();
  await tick();
  flushSync();
}

function text(): string {
  return document.body.textContent ?? '';
}

beforeEach(() => {
  vi.spyOn(api, 'listBudgets').mockResolvedValue([]);
});

afterEach(() => {
  vi.restoreAllMocks();
  document.body.innerHTML = '';
  window.history.replaceState(null, '', '/');
});

describe('App', () => {
  it('renders the All Budgets empty state at /', async () => {
    const component = await renderAt('/');

    expect(window.location.pathname).toBe('/');
    expect(text()).toContain('Budgets');
    expect(text()).toContain('0 active budgets');
    expect(text()).toContain('No budgets yet');
    expect(document.querySelector('[aria-live="polite"]')).not.toBeNull();

    unmount(component);
  });

  it('navigates to the create screen without a reload', async () => {
    const component = await renderAt('/');

    document.querySelector<HTMLAnchorElement>('a[href="/new"]')?.click();
    flushSync();

    expect(window.location.pathname).toBe('/new');
    expect(text()).toContain('Budget setup');
    expect(text()).toContain('Create a budget');

    unmount(component);
  });

  it('opens a deep-linked budget tracker and its edit screen', async () => {
    const component = await renderAt('/b/Dinner%20Party');

    expect(text()).toContain('Dinner Party');
    expect(text()).toContain('Budget tracker');
    const edit = document.querySelector<HTMLAnchorElement>('a[href="/b/Dinner%20Party/edit"]');
    expect(edit).not.toBeNull();

    edit?.click();
    flushSync();

    expect(window.location.pathname).toBe('/b/Dinner%20Party/edit');
    expect(text()).toContain('Budget setup');
    expect(text()).toContain('Update the limit or rename this budget');

    unmount(component);
  });

  it('renders the edit screen on a direct load', async () => {
    const component = await renderAt('/b/Dinner%20Party/edit');

    expect(text()).toContain('Dinner Party');
    expect(text()).toContain('Editing budget');

    unmount(component);
  });

  it('renders Not Found for unknown routes', async () => {
    const component = await renderAt('/nope');

    expect(text()).toContain('Page not found');
    expect(text()).toContain('/nope');
    expect(document.querySelector<HTMLAnchorElement>('a[href="/"]')).not.toBeNull();

    unmount(component);
  });

  it('tracks browser back/forward through popstate', async () => {
    const component = await renderAt('/');
    expect(text()).toContain('No budgets yet');

    window.history.pushState(null, '', '/b/Dinner%20Party');
    window.dispatchEvent(new PopStateEvent('popstate'));
    flushSync();
    expect(text()).toContain('Budget tracker');

    window.history.replaceState(null, '', '/');
    window.dispatchEvent(new PopStateEvent('popstate'));
    flushSync();
    await settle();
    expect(text()).toContain('No budgets yet');

    unmount(component);
  });
});
