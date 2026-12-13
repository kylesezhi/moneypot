<script lang="ts">
  import AppShell from './lib/components/AppShell.svelte';
  import ToastHost from './lib/components/ToastHost.svelte';
  import { toasts } from './lib/toasts.svelte';
</script>

<AppShell>
  {#snippet topbar()}
    <div>
      <h1 class="font-display text-headline-lg-mobile text-primary">Moneypot</h1>
      <p class="mt-xs font-body text-body-sm text-on-surface-variant">
        Budget tracking, backed by plain text.
      </p>
    </div>
  {/snippet}

  <!-- Temporary toast trigger; replaced when the app shell lands (T4.12). -->
  <div class="flex flex-wrap gap-sm">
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
</AppShell>

<ToastHost />
