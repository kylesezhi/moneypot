// Sessionless toast store: success/error messages live only in memory and
// disappear automatically (or when the user closes them).

export type ToastKind = 'error' | 'success';

export interface Toast {
  id: number;
  kind: ToastKind;
  message: string;
}

export interface ToastOptions {
  /** Milliseconds before auto-dismiss; 0 keeps the toast until closed. */
  durationMs?: number;
}

const DEFAULT_DURATION_MS: Record<ToastKind, number> = {
  success: 4000,
  error: 8000,
};

class ToastStore {
  items = $state<Toast[]>([]);

  private nextId = 1;
  private readonly timers = new Map<number, ReturnType<typeof setTimeout>>();

  show(kind: ToastKind, message: string, options: ToastOptions = {}): number {
    const id = this.nextId++;
    this.items.push({ id, kind, message });

    const duration = options.durationMs ?? DEFAULT_DURATION_MS[kind];
    if (duration > 0) {
      this.timers.set(
        id,
        setTimeout(() => this.dismiss(id), duration),
      );
    }
    return id;
  }

  success(message: string, options: ToastOptions = {}): number {
    return this.show('success', message, options);
  }

  error(message: string, options: ToastOptions = {}): number {
    return this.show('error', message, options);
  }

  dismiss(id: number): void {
    const timer = this.timers.get(id);
    if (timer !== undefined) {
      clearTimeout(timer);
      this.timers.delete(id);
    }
    this.items = this.items.filter((toast) => toast.id !== id);
  }

  clear(): void {
    for (const timer of this.timers.values()) {
      clearTimeout(timer);
    }
    this.timers.clear();
    this.items = [];
  }
}

export const toasts = new ToastStore();
