// @vitest-environment jsdom

import { createRawSnippet, flushSync, mount, unmount } from 'svelte';
import { afterEach, describe, expect, it, vi } from 'vitest';

import Modal from './Modal.svelte';

const children = createRawSnippet(() => ({
  render: () => `
    <div>
      <button id="cancel">Cancel</button>
      <button id="confirm">Delete</button>
    </div>
  `,
}));

afterEach(() => {
  document.body.innerHTML = '';
});

describe('Modal', () => {
  it('renders nothing while closed', () => {
    const component = mount(Modal, {
      target: document.body,
      props: { open: false, title: 'Delete expense?', onClose: () => {}, children },
    });

    expect(document.querySelector('[role="dialog"]')).toBeNull();
    unmount(component);
  });

  it('renders a labelled modal dialog with a close button', () => {
    const component = mount(Modal, {
      target: document.body,
      props: {
        open: true,
        title: 'Delete expense?',
        description: 'This removes the entry.',
        onClose: () => {},
        children,
      },
    });

    flushSync();
    const dialog = document.querySelector('[role="dialog"]') as HTMLElement;
    expect(dialog).not.toBeNull();
    expect(dialog.getAttribute('aria-modal')).toBe('true');
    const titleId = dialog.getAttribute('aria-labelledby');
    expect(titleId).toBeTruthy();
    expect(document.getElementById(titleId as string)?.textContent).toBe('Delete expense?');
    const descriptionId = dialog.getAttribute('aria-describedby');
    expect(document.getElementById(descriptionId as string)?.textContent).toBe(
      'This removes the entry.',
    );
    expect(document.querySelectorAll('button[aria-label="Close dialog"]')).toHaveLength(2);
    expect(document.getElementById('confirm')).not.toBeNull();

    unmount(component);
  });

  it('focuses the requested control', () => {
    const component = mount(Modal, {
      target: document.body,
      props: {
        open: true,
        title: 'Delete expense?',
        onClose: () => {},
        initialFocus: '#cancel',
        children,
      },
    });

    flushSync();
    expect(document.activeElement?.id).toBe('cancel');
    unmount(component);
  });

  it('calls onClose for Escape, backdrop, and the close button', () => {
    const onClose = vi.fn();
    const component = mount(Modal, {
      target: document.body,
      props: { open: true, title: 'Delete expense?', onClose, children },
    });

    flushSync();
    document.dispatchEvent(
      new KeyboardEvent('keydown', { key: 'Escape', bubbles: true, cancelable: true }),
    );
    expect(onClose).toHaveBeenCalledTimes(1);

    const backdrop = document.querySelectorAll<HTMLButtonElement>(
      'button[aria-label="Close dialog"]',
    )[0];
    backdrop.click();
    expect(onClose).toHaveBeenCalledTimes(2);

    const close = document.querySelectorAll<HTMLButtonElement>(
      'button[aria-label="Close dialog"]',
    )[1];
    close.click();
    expect(onClose).toHaveBeenCalledTimes(3);

    unmount(component);
  });

  it('restores focus to the opener on unmount', () => {
    const opener = document.createElement('button');
    opener.id = 'opener';
    document.body.appendChild(opener);
    opener.focus();

    const component = mount(Modal, {
      target: document.body,
      props: { open: true, title: 'Delete expense?', onClose: () => {}, children },
    });
    flushSync();
    expect(document.activeElement?.id).not.toBe('opener');

    unmount(component);
    expect(document.activeElement?.id).toBe('opener');
  });
});
