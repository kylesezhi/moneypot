// Focus-management action for modal dialogs: focuses the first useful control,
// traps Tab/Shift+Tab, closes on Escape, and restores focus on teardown.

export interface ModalFocusOptions {
  onClose: () => void;
  /** Selector for the control to focus first; falls back to [data-autofocus]. */
  initialFocus?: string;
}

const FOCUSABLE =
  'a[href], button:not([disabled]), input:not([disabled]), select:not([disabled]), textarea:not([disabled]), [tabindex]:not([tabindex="-1"])';

/** Visible-by-attribute focusable descendants in DOM order. */
export function getFocusable(root: HTMLElement): HTMLElement[] {
  return Array.from(root.querySelectorAll<HTMLElement>(FOCUSABLE)).filter(
    (element) => !element.hasAttribute('hidden') && element.getAttribute('aria-hidden') !== 'true',
  );
}

export function modalFocus(node: HTMLElement, options: ModalFocusOptions) {
  let current = options;
  const previous = document.activeElement instanceof HTMLElement ? document.activeElement : null;

  focusInitial();

  function focusInitial(): void {
    const preferred = current.initialFocus
      ? node.querySelector<HTMLElement>(current.initialFocus)
      : null;
    const target =
      preferred ??
      node.querySelector<HTMLElement>('[data-autofocus]') ??
      getFocusable(node)[0] ??
      node;
    target.focus();
  }

  function handleKeydown(event: KeyboardEvent): void {
    if (event.key === 'Escape') {
      event.preventDefault();
      current.onClose();
      return;
    }
    if (event.key !== 'Tab') {
      return;
    }

    const focusable = getFocusable(node);
    if (focusable.length === 0) {
      event.preventDefault();
      node.focus();
      return;
    }

    const first = focusable[0];
    const last = focusable[focusable.length - 1];
    const active = document.activeElement;

    if (active === node || !node.contains(active)) {
      event.preventDefault();
      (event.shiftKey ? last : first).focus();
      return;
    }
    if (event.shiftKey && active === first) {
      event.preventDefault();
      last.focus();
      return;
    }
    if (!event.shiftKey && active === last) {
      event.preventDefault();
      first.focus();
    }
  }

  document.addEventListener('keydown', handleKeydown);

  return {
    update(next: ModalFocusOptions): void {
      current = next;
    },
    destroy(): void {
      document.removeEventListener('keydown', handleKeydown);
      previous?.focus();
    },
  };
}
