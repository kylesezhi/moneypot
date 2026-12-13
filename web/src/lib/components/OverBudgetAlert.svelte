<script lang="ts">
  import { formatMinor } from '../money';
  import type { Currency } from '../types';
  import Banner from './Banner.svelte';

  interface Props {
    /** Amount over the limit, in minor units (a positive overage). */
    amount: number;
    currency: Currency;
    class?: string;
  }

  let { amount, currency, class: className = '' }: Props = $props();

  const overage = $derived(Math.abs(amount));
</script>

<Banner tone="error" title="Exceeding by {formatMinor(overage, currency)}" class={className}>
  <p>Keep adding expenses below.</p>
</Banner>
