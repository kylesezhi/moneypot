<script lang="ts">
  import type { Snippet } from 'svelte';

  let { topbar, children }: { topbar?: Snippet; children: Snippet } = $props();
</script>

<div class="min-h-dvh w-full overflow-x-clip bg-surface text-on-surface">
  <div
    class="mx-auto flex min-h-dvh w-full max-w-md flex-col px-xl pb-[calc(2rem+env(safe-area-inset-bottom))] pt-[calc(1.5rem+env(safe-area-inset-top))]"
  >
    {#if topbar}
      <header class="flex min-h-11 items-center justify-between gap-md">
        {@render topbar()}
      </header>
    {/if}

    <main class="flex flex-1 flex-col gap-xl {topbar ? 'pt-xl' : ''}">
      {@render children()}
    </main>
  </div>
</div>
