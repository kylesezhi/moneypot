<script lang="ts">
  import { onMount } from 'svelte';
  import { api } from '../lib/api';
  import AppLink from '../lib/components/AppLink.svelte';
  import Card from '../lib/components/Card.svelte';
  import ErrorBanner from '../lib/components/ErrorBanner.svelte';
  import Icon from '../lib/components/Icon.svelte';
  import { errorMessage } from '../lib/errors';
  import type { BudgetSummary } from '../lib/types';

  interface Props {
    onNavigate: (path: string) => void;
  }

  let { onNavigate }: Props = $props();

  let budgets = $state<BudgetSummary[] | null>(null);
  let loading = $state(true);
  let error = $state<string | null>(null);

  const primaryLink =
    'inline-flex min-h-11 items-center justify-center gap-xs rounded-full bg-primary px-xl py-md font-label text-label-lg text-on-primary transition-colors duration-state-change ease-state-change hover:bg-primary-container focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-primary focus-visible:ring-offset-2 active:scale-[0.98]';

  async function load(): Promise<void> {
    loading = true;
    error = null;
    try {
      budgets = await api.listBudgets();
    } catch (failure) {
      error = errorMessage(failure);
    } finally {
      loading = false;
    }
  }

  onMount(() => {
    void load();
  });
</script>

<section class="flex flex-col gap-md" aria-label="All budgets">
  {#if loading && budgets === null}
    <Card tone="filled" padding="lg" class="flex items-center justify-center py-2xl">
      <p role="status" class="font-body text-body-sm text-on-surface-variant">Loading budgets…</p>
    </Card>
  {:else if error && budgets === null}
    <ErrorBanner message={error} onRetry={() => void load()} />
  {:else if budgets && budgets.length === 0}
    <Card class="flex flex-col items-center gap-md py-3xl text-center">
      <Icon name="info" size="lg" class="text-primary" />
      <h2 class="font-headline text-headline-lg-mobile text-on-surface">No budgets yet</h2>
      <p class="max-w-xs font-body text-body-sm text-on-surface-variant text-pretty">
        Create a budget to start tracking spending against a soft limit.
      </p>
      <AppLink href="/new" {onNavigate} class={primaryLink}>New budget</AppLink>
    </Card>
  {:else if error}
    <ErrorBanner message={error} onRetry={() => void load()} />
  {/if}

  {#if budgets && budgets.length > 0}
    <ul class="flex flex-col gap-md">
      {#each budgets as budget (budget.name)}
        <li>
          <Card class="flex items-center justify-between gap-md">
            <p class="min-w-0 break-words font-headline text-title-md text-on-surface">
              {budget.name}
            </p>
            <p class="font-mono text-mono-sm text-on-surface-variant tabular-nums">
              {budget.percentUsed}% used
            </p>
          </Card>
        </li>
      {/each}
    </ul>
  {/if}
</section>
