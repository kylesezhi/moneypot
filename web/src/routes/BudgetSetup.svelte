<script lang="ts">
  import { onMount } from 'svelte';
  import { ApiError, api } from '../lib/api';
  import AppLink from '../lib/components/AppLink.svelte';
  import Button from '../lib/components/Button.svelte';
  import Card from '../lib/components/Card.svelte';
  import CurrencyToggle from '../lib/components/CurrencyToggle.svelte';
  import ErrorBanner from '../lib/components/ErrorBanner.svelte';
  import Field from '../lib/components/Field.svelte';
  import Icon from '../lib/components/Icon.svelte';
  import { errorMessage } from '../lib/errors';
  import { currencyExponent, parseMinor } from '../lib/money';
  import { budgetHref } from '../lib/router';
  import { toasts } from '../lib/toasts.svelte';
  import type { Currency } from '../lib/types';
  import {
    isDuplicateBudgetName,
    normalizeBudgetName,
    validateBudgetName,
    validateLimit,
  } from '../lib/validation';

  interface Props {
    mode: 'create' | 'edit';
    name?: string;
    onNavigate: (path: string) => void;
  }

  let { mode, name, onNavigate }: Props = $props();

  let budgetName = $state('');
  let currency = $state<Currency>('USD');
  let limit = $state('');
  let nameError = $state<string | undefined>();
  let limitError = $state<string | undefined>();
  let formError = $state<string | null>(null);
  let saving = $state(false);
  let existingNames = $state<string[]>([]);

  const isCreate = $derived(mode === 'create');
  const limitPrefix = $derived(currency === 'CLP' ? 'CLP $' : '$');
  const limitPlaceholder = $derived(currency === 'CLP' ? '600000' : '1250.00');
  const limitHint = $derived(currency === 'CLP' ? 'Whole units only' : 'Up to 2 decimal places');

  const cancelHref = $derived(mode === 'create' || !name ? '/' : `/b/${encodeURIComponent(name)}`);
  const secondaryLink =
    'inline-flex min-h-11 items-center justify-center gap-xs rounded-full bg-secondary-container px-lg py-sm font-label text-label-lg text-on-secondary-container transition-colors duration-state-change ease-state-change hover:bg-surface-container-high focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-primary';

  onMount(() => {
    if (mode !== 'create') {
      return;
    }
    void api
      .listBudgets()
      .then((budgets) => {
        existingNames = budgets.map((budget) => budget.name);
      })
      .catch(() => {
        // The server still enforces uniqueness; a failed preload is not fatal.
      });
  });

  function selectCurrency(next: Currency): void {
    if (currency === next) {
      return;
    }
    currency = next;
    limitError = undefined;
  }

  async function submit(event: SubmitEvent): Promise<void> {
    event.preventDefault();
    if (!isCreate || saving) {
      return;
    }
    formError = null;

    nameError = validateBudgetName(budgetName) ?? undefined;
    if (!nameError && isDuplicateBudgetName(budgetName, existingNames)) {
      nameError = 'A budget with this name already exists.';
    }
    limitError = validateLimit(limit, currency) ?? undefined;

    if (nameError || limitError) {
      return;
    }

    let max: number;
    try {
      max = parseMinor(limit.trim(), currencyExponent(currency));
    } catch (failure) {
      limitError = failure instanceof Error ? failure.message : 'Enter a valid limit.';
      return;
    }

    saving = true;
    try {
      const created = await api.createBudget({
        name: normalizeBudgetName(budgetName),
        max,
        currency,
      });
      toasts.success('Budget created');
      onNavigate(budgetHref(created.name));
    } catch (failure) {
      if (failure instanceof ApiError && (failure.status === 409 || failure.code === 'conflict')) {
        nameError = 'A budget with this name already exists.';
      } else {
        formError = errorMessage(failure);
      }
    } finally {
      saving = false;
    }
  }
</script>

<section class="flex flex-col gap-xl" aria-label="Budget setup">
  {#if isCreate}
    <Card class="flex flex-col gap-xl">
      <form class="flex flex-col gap-xl" onsubmit={submit}>
        {#if formError}
          <ErrorBanner message={formError} title="Could not create budget" />
        {/if}

        <Field
          id="setup-name"
          label="Trip or project name"
          bind:value={budgetName}
          placeholder="Kyoto 5-Day Trip"
          required
          disabled={saving}
          error={nameError}
          maxlength={100}
          autocomplete="off"
        />

        <div class="flex flex-col gap-xs">
          <span class="font-label text-label-sm text-on-surface-variant">Budget currency</span>
          <CurrencyToggle value={currency} onSelect={selectCurrency} disabled={saving} />
        </div>

        <Field
          id="setup-limit"
          label="Preset budget limit"
          type="text"
          bind:value={limit}
          placeholder={limitPlaceholder}
          required
          disabled={saving}
          error={limitError}
          hint={limitHint}
          prefix={limitPrefix}
          mono
          inputmode="decimal"
        />

        <div class="flex items-start gap-md rounded-md bg-surface-container-low p-lg">
          <Icon name="info" class="mt-xs shrink-0 text-primary" />
          <div class="flex flex-col gap-xs">
            <span class="font-label text-label-lg text-on-surface">Soft limit tracking</span>
            <p class="font-body text-body-sm text-on-surface-variant text-pretty">
              Passing your preset limit never locks your tracker. You can keep adding expenses and
              see the exact amount above budget.
            </p>
          </div>
        </div>

        <Button type="submit" class="w-full" disabled={saving}>
          {saving ? 'Saving…' : 'Save budget'}
        </Button>
      </form>
    </Card>
  {:else}
    <Card class="flex flex-col gap-md">
      <div class="flex items-center gap-sm text-primary">
        <Icon name="tune" size="sm" />
        <p class="font-mono text-mono-sm tabular-nums">Editing budget</p>
      </div>
      <h2 class="break-words font-headline text-title-md text-on-surface">{name}</h2>
      <p class="font-body text-body-sm text-on-surface-variant text-pretty">
        The edit form will render here.
      </p>
      <div>
        <AppLink href={cancelHref} {onNavigate} class={secondaryLink}>Cancel</AppLink>
      </div>
    </Card>
  {/if}
</section>
