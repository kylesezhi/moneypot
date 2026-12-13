// @vitest-environment jsdom

import { afterEach, describe, expect, it, vi } from 'vitest';

import { getFocusable, modalFocus } from './modalFocus';

function setup(initialFocus?: string) {
  document.body.innerHTML = `
    <button id="before">Before</button>
    <div id="dialog" tabindex="-1">
      <button id="first">First</button>
      <input id="middle" />
      <button id="last">Last</button>
      <button id="disabled" disabled>Disabled</button>
    </div>
    <button id="after">After</button>
  `;

  const dialog = document.getElementById('dialog') as HTMLElement;
  const before = document.getElementById('before') as HTMLElement;
  before.focus();

  const onClose = vi.fn();
  const action = modalFocus(dialog, { onClose, initialFocus });
  return { dialog, before, onClose, action };
}

afterEach(() => {
  document.body.innerHTML = '';
});

describe('modalFocus', () => {
  it('focuses the first control by default', () => {
    setup();
    expect(document.activeElement?.id).toBe('first');
  });

  it('honours an initial focus selector', () => {
    setup('#last');
    expect(document.activeElement?.id).toBe('last');
  });

  it('wraps Tab from the last control to the first', () => {
    const { dialog } = setup();
    document.getElementById('last')?.focus();

    const event = new KeyboardEvent('keydown', { key: 'Tab', bubbles: true, cancelable: true });
    document.dispatchEvent(event);

    expect(event.defaultPrevented).toBe(true);
    expect(document.activeElement?.id).toBe('first');
    expect(dialog.contains(document.activeElement)).toBe(true);
  });

  it('wraps Shift+Tab from the first control to the last', () => {
    setup();

    const event = new KeyboardEvent('keydown', {
      key: 'Tab',
      shiftKey: true,
      bubbles: true,
      cancelable: true,
    });
    document.dispatchEvent(event);

    expect(event.defaultPrevented).toBe(true);
    expect(document.activeElement?.id).toBe('last');
  });

  it('pulls focus back inside when it starts on the dialog container', () => {
    const { dialog } = setup();
    dialog.focus();

    document.dispatchEvent(
      new KeyboardEvent('keydown', { key: 'Tab', shiftKey: true, bubbles: true, cancelable: true }),
    );
    expect(document.activeElement?.id).toBe('last');
  });

  it('closes on Escape', () => {
    const { onClose } = setup();

    const event = new KeyboardEvent('keydown', { key: 'Escape', bubbles: true, cancelable: true });
    document.dispatchEvent(event);

    expect(event.defaultPrevented).toBe(true);
    expect(onClose).toHaveBeenCalledTimes(1);
  });

  it('restores focus on destroy', () => {
    const { before, action } = setup();
    expect(document.activeElement?.id).toBe('first');

    action.destroy();
    expect(document.activeElement).toBe(before);
  });

  it('lists only usable focus targets', () => {
    const { dialog } = setup();
    expect(getFocusable(dialog).map((element) => element.id)).toEqual(['first', 'middle', 'last']);
  });
});
