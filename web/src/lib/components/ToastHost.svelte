<script lang="ts">
  import { toasts } from '../toasts.svelte';
</script>

<div
  class="pointer-events-none fixed inset-x-0 bottom-0 z-50 flex justify-center px-lg pb-[calc(1rem+env(safe-area-inset-bottom))]"
  aria-live="polite"
  aria-atomic="false"
>
  <ul class="flex w-full max-w-md flex-col gap-sm">
    {#each toasts.items as toast (toast.id)}
      <li
        role={toast.kind === 'error' ? 'alert' : 'status'}
        class="pointer-events-auto flex items-start gap-md rounded-md border p-md shadow-lg {toast.kind ===
        'error'
          ? 'border-error/30 bg-error-container text-on-error-container'
          : 'border-primary/20 bg-primary-container text-on-primary-container'}"
      >
        <p class="min-w-0 flex-1 py-sm font-body text-body-sm">{toast.message}</p>
        <button
          type="button"
          onclick={() => toasts.dismiss(toast.id)}
          aria-label="Dismiss notification"
          class="-mr-sm -mt-sm inline-flex h-11 w-11 shrink-0 items-center justify-center rounded-full text-title-md transition-colors duration-state-change ease-state-change hover:bg-on-surface/10 focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-primary"
        >
          <span aria-hidden="true">×</span>
        </button>
      </li>
    {/each}
  </ul>
</div>
