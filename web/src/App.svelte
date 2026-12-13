<script lang="ts">
  import AppShell from './lib/components/AppShell.svelte';
  import Gallery from './lib/components/Gallery.svelte';
  import ToastHost from './lib/components/ToastHost.svelte';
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

  <!-- Temporary component gallery; replaced when the app shell lands (T4.12). -->
  <Gallery />
</AppShell>

<ToastHost />
