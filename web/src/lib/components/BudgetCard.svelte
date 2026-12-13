<script lang="ts">
  import { formatMinor } from '../money';
  import { budgetHref } from '../router';
  import type { BudgetSummary } from '../types';
  import AppLink from './AppLink.svelte';

  interface Props {
    budget: BudgetSummary;
    onNavigate: (path: string) => void;
  }

  let { budget, onNavigate }: Props = $props();

  const currency = $derived(budget.currency);
  const overage = $derived(Math.abs(budget.remaining));
  const itemLabel = $derived(`${budget.entryCount} ${budget.entryCount === 1 ? 'item' : 'items'}`);
  const needsAttention = $derived(budget.readOnly || budget.warnings.length > 0);
</script>

<AppLink
  href={budgetHref(budget.name)}
  {onNavigate}
  class="budget-card flex flex-col gap-md rounded-xl bg-surface-container-lowest p-xl text-on-surface transition-colors duration-state-change ease-state-change hover:bg-surface-container-low focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-primary"
>
  <div class="flex items-baseline justify-between gap-sm">
    <div class="flex min-w-0 flex-wrap items-center gap-xs">
      <h2 class="break-words font-headline text-title-md text-on-surface">{budget.name}</h2>
      {#if needsAttention}
        <span
          class="rounded-full bg-surface-container-high px-sm py-xs font-label text-label-sm text-on-surface-variant"
        >
          Needs attention
        </span>
      {/if}
    </div>
    <span class="shrink-0 font-mono text-mono-sm text-on-surface-variant tabular-nums">
      {budget.percentUsed}% used
    </span>
  </div>

  <div class="flex flex-col gap-xs">
    <p
      class="font-display text-headline-lg-mobile tabular-nums {budget.overBudget
        ? 'text-error'
        : 'text-on-surface'}"
    >
      {budget.overBudget
        ? formatMinor(budget.remaining, currency)
        : `${formatMinor(budget.remaining, currency)} left`}
    </p>
    <p class="font-body text-body-sm text-on-surface-variant tabular-nums">
      {formatMinor(budget.spent, currency)} spent of {formatMinor(budget.max, currency)}
    </p>
  </div>

  {#if budget.overBudget}
    <div
      class="flex items-center justify-between gap-sm rounded-md bg-error-container px-md py-sm text-on-error-container"
    >
      <span class="font-label text-label-sm tabular-nums">
        Exceeding by {formatMinor(overage, currency)}
      </span>
      <span class="font-mono text-mono-sm tabular-nums">{itemLabel}</span>
    </div>
  {:else}
    <div class="flex items-center justify-end">
      <span class="font-mono text-mono-sm text-on-surface-variant tabular-nums">{itemLabel}</span>
    </div>
  {/if}
</AppLink>
