// @vitest-environment jsdom

import { flushSync, mount, unmount } from 'svelte';
import { afterEach, describe, expect, it } from 'vitest';

import App from './App.svelte';

function renderAt(path: string) {
  window.history.replaceState(null, '', path);
  const component = mount(App, { target: document.body });
  flushSync();
  return component;
}

function text(): string {
  return document.body.textContent ?? '';
}

afterEach(() => {
  document.body.innerHTML = '';
  window.history.replaceState(null, '', '/');
});

describe('App', () => {
  it('renders the All Budgets placeholder at /', () => {
    const component = renderAt('/');

    expect(window.location.pathname).toBe('/');
    expect(text()).toContain('Budgets');
    expect(text()).toContain('0 active budgets');
    expect(text()).toContain('No budgets yet');
    expect(document.querySelector('[aria-live="polite"]')).not.toBeNull();

    unmount(component);
  });

  it('navigates to the create screen without a reload', () => {
    const component = renderAt('/');

    document.querySelector<HTMLAnchorElement>('a[href="/new"]')?.click();
    flushSync();

    expect(window.location.pathname).toBe('/new');
    expect(text()).toContain('Budget setup');
    expect(text()).toContain('Create a budget');

    unmount(component);
  });

  it('opens a deep-linked budget tracker and its edit screen', () => {
    const component = renderAt('/b/Dinner%20Party');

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

  it('renders the edit screen on a direct load', () => {
    const component = renderAt('/b/Dinner%20Party/edit');

    expect(text()).toContain('Dinner Party');
    expect(text()).toContain('Editing budget');

    unmount(component);
  });

  it('renders Not Found for unknown routes', () => {
    const component = renderAt('/nope');

    expect(text()).toContain('Page not found');
    expect(text()).toContain('/nope');
    expect(document.querySelector<HTMLAnchorElement>('a[href="/"]')).not.toBeNull();

    unmount(component);
  });

  it('tracks browser back/forward through popstate', () => {
    const component = renderAt('/');
    expect(text()).toContain('No budgets yet');

    window.history.pushState(null, '', '/b/Dinner%20Party');
    window.dispatchEvent(new PopStateEvent('popstate'));
    flushSync();
    expect(text()).toContain('Budget tracker');

    window.history.replaceState(null, '', '/');
    window.dispatchEvent(new PopStateEvent('popstate'));
    flushSync();
    expect(text()).toContain('No budgets yet');

    unmount(component);
  });
});
