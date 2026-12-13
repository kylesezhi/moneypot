<script lang="ts">
  import ToastHost from './lib/components/ToastHost.svelte';
  import { toasts } from './lib/toasts.svelte';
</script>

<main class="min-h-screen bg-surface px-xl py-2xl text-on-surface">
  <h1 class="font-display text-headline-lg-mobile text-primary">Moneypot</h1>
  <p class="mt-md font-body text-body-md text-on-surface-variant">
    Budget tracking, backed by plain text.
  </p>

  <!-- Temporary toast trigger; replaced when the app shell lands (T4.12). -->
  <div class="mt-xl flex gap-sm">
    <button
      type="button"
      class="rounded-full bg-primary px-lg py-sm font-label text-label-lg text-on-primary"
      onclick={() => toasts.success('Budget saved.')}
    >
      Show success toast
    </button>
    <button
      type="button"
      class="rounded-full bg-error-container px-lg py-sm font-label text-label-lg text-on-error-container"
      onclick={() => toasts.error('Could not load budgets.')}
    >
      Show error toast
    </button>
  </div>
</main>

<ToastHost />
