<script lang="ts">
  import { api } from '../lib/api';
  import AppLink from '../lib/components/AppLink.svelte';
  import Card from '../lib/components/Card.svelte';
  import ErrorBanner from '../lib/components/ErrorBanner.svelte';
  import OverBudgetAlert from '../lib/components/OverBudgetAlert.svelte';
  import ProgressMeter from '../lib/components/ProgressMeter.svelte';
  import WarningBanner from '../lib/components/WarningBanner.svelte';
  import { errorMessage, isNotFound } from '../lib/errors';
  import { formatMinor } from '../lib/money';
  import type { BudgetDetail } from '../lib/types';

  interface Props {
    name: string;
    onNavigate: (path: string) => void;
  }

  let { name, onNavigate }: Props = $props();

  let detail = $state<BudgetDetail | null>(null);
  let loading = $state(true);
  let error = $state<string | null>(null);
  let notFound = $state(false);
  let requestId = 0;

  const primaryLink =
    'inline-flex min-h-11 items-center justify-center gap-xs rounded-full bg-primary px-xl py-md font-label text-label-lg text-on-primary transition-colors duration-state-change ease-state-change hover:bg-primary-container focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-primary focus-visible:ring-offset-2 active:scale-[0.98]';

  async function load(targetName: string): Promise<void> {
    const id = ++requestId;
    loading = true;
    error = null;
    notFound = false;
    try {
      const next = await api.getBudget(targetName);
      if (id === requestId) {
        detail = next;
      }
    } catch (failure) {
      if (id !== requestId) {
        return;
      }
      detail = null;
      if (isNotFound(failure)) {
        notFound = true;
      } else {
        error = errorMessage(failure);
      }
    } finally {
      if (id === requestId) {
        loading = false;
      }
    }
  }

  $effect(() => {
    const currentName = name;
    void load(currentName);
  });
</script>

<section class="flex flex-col gap-xl" aria-label="Budget tracker">
  {#if loading && !detail && !notFound && !error}
    <Card tone="filled" padding="lg" class="flex items-center justify-center py-2xl">
      <p role="status" class="font-body text-body-sm text-on-surface-variant">Loading budget…</p>
    </Card>
  {:else if notFound}
    <Card class="flex flex-col items-center gap-md py-3xl text-center">
      <h2 class="font-headline text-headline-lg-mobile text-on-surface">Budget not found</h2>
      <p class="max-w-xs font-body text-body-sm text-on-surface-variant text-pretty">
        No budget named <code class="break-all font-mono text-mono-sm">{name}</code> exists in the data
        directory.
      </p>
      <AppLink href="/" {onNavigate} class={primaryLink}>Back to budgets</AppLink>
    </Card>
  {:else if error}
    <ErrorBanner message={error} onRetry={() => void load(name)} />
  {:else if detail}
    {#if detail.warnings.length > 0}
      <WarningBanner warnings={detail.warnings} />
    {/if}

    <section aria-label="Budget progress">
      <Card class="flex flex-col gap-lg">
        <div class="flex flex-col gap-xs">
          <div class="flex items-baseline justify-between gap-sm">
            <p
              class="font-display text-display-lg-mobile tabular-nums {detail.overBudget
                ? 'text-error'
                : 'text-on-surface'}"
            >
              {detail.overBudget
                ? formatMinor(detail.remaining, detail.currency)
                : `${formatMinor(detail.remaining, detail.currency)} left`}
            </p>
            <span class="shrink-0 font-mono text-mono-sm text-on-surface-variant tabular-nums">
              {detail.percentUsed}% used
            </span>
          </div>
          <p class="font-body text-body-sm text-on-surface-variant tabular-nums">
            {`${formatMinor(detail.spent, detail.currency)} spent of ${formatMinor(
              detail.max,
              detail.currency,
            )}`}
          </p>
        </div>

        <ProgressMeter percentUsed={detail.percentUsed} overBudget={detail.overBudget} />

        {#if detail.overBudget}
          <OverBudgetAlert amount={Math.abs(detail.remaining)} currency={detail.currency} />
        {/if}
      </Card>
    </section>

    <Card tone="filled" padding="lg">
      <p class="font-label text-label-lg text-on-surface">Record expense</p>
      <p class="mt-xs font-body text-body-sm text-on-surface-variant">
        The expense form and ledger arrive with the next screens.
      </p>
    </Card>
  {/if}
</section>
