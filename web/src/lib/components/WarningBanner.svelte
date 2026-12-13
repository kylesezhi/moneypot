<script lang="ts">
  import type { Warning } from '../types';
  import Banner from './Banner.svelte';

  interface Props {
    warnings: Warning[];
    class?: string;
  }

  let { warnings, class: className = '' }: Props = $props();
</script>

<Banner tone="warning" title="This budget needs attention" class={className}>
  <p>This file has problems that block editing. Fix it by hand, then reload.</p>
  <ul class="mt-xs flex list-disc flex-col gap-xs pl-lg font-mono text-mono-sm">
    {#each warnings as warning, index (index)}
      <li>Line {warning.line}: {warning.message}</li>
    {/each}
  </ul>
</Banner>
