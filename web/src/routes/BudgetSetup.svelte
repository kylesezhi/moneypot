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
  import Modal from '../lib/components/Modal.svelte';
  import { STALE_MESSAGE, errorMessage, isNotFound, isStale } from '../lib/errors';
  import { currencyExponent, minorToDecimal, parseMinor } from '../lib/money';
  import { budgetHref } from '../lib/router';
  import { toasts } from '../lib/toasts.svelte';
  import type { BudgetDetail, Currency } from '../lib/types';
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

  let detail = $state<BudgetDetail | null>(null);
  let loading = $state(false);
  let loadError = $state<string | null>(null);
  let notFound = $state(false);
  let requestId = 0;

  let showArchive = $state(false);
  let archiving = $state(false);
  let archiveError = $state<string | null>(null);

  const isCreate = $derived(mode === 'create');
  const readOnly = $derived(detail?.readOnly ?? false);
  const limitPrefix = $derived(currency === 'CLP' ? 'CLP $' : '$');
  const limitPlaceholder = $derived(currency === 'CLP' ? '600000' : '1250.00');
  const limitHint = $derived(currency === 'CLP' ? 'Whole units only' : 'Up to 2 decimal places');
  const formTitle = $derived(isCreate ? 'Create a budget' : 'Edit budget');
  const submitLabel = $derived(
    isCreate ? (saving ? 'Creating…' : 'Save budget') : saving ? 'Saving…' : 'Save changes',
  );
  const readOnlyLimitCopy =
    'The limit is read-only while the file has warnings. You can still rename or archive this budget.';

  const primaryLink =
    'inline-flex min-h-11 items-center justify-center gap-xs rounded-full bg-primary px-xl py-md font-label text-label-lg text-on-primary transition-colors duration-state-change ease-state-change hover:bg-primary-container focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-primary focus-visible:ring-offset-2 active:scale-[0.98]';

  onMount(() => {
    void api
      .listBudgets()
      .then((budgets) => {
        existingNames = budgets.map((budget) => budget.name);
      })
      .catch(() => {
        // The server still enforces uniqueness; a failed preload is not fatal.
      });
  });

  async function loadDetail(targetName: string): Promise<void> {
    const id = ++requestId;
    loading = true;
    loadError = null;
    notFound = false;
    try {
      const next = await api.getBudget(targetName);
      if (id !== requestId) {
        return;
      }
      detail = next;
      budgetName = next.name;
      currency = next.currency;
      limit = minorToDecimal(next.max, next.currency);
    } catch (failure) {
      if (id !== requestId) {
        return;
      }
      detail = null;
      if (isNotFound(failure)) {
        notFound = true;
      } else {
        loadError = errorMessage(failure);
      }
    } finally {
      if (id === requestId) {
        loading = false;
      }
    }
  }

  $effect(() => {
    if (mode !== 'edit' || !name) {
      return;
    }
    const target = name;
    void loadDetail(target);
  });

  function selectCurrency(next: Currency): void {
    if (isCreate === false || currency === next) {
      return;
    }
    currency = next;
    limitError = undefined;
  }

  async function submit(event: SubmitEvent): Promise<void> {
    event.preventDefault();
    if (saving) {
      return;
    }
    formError = null;

    const current = isCreate ? null : detail;
    if (!isCreate && !current) {
      return;
    }

    nameError = validateBudgetName(budgetName) ?? undefined;
    if (!nameError && isDuplicateBudgetName(budgetName, existingNames, current?.name)) {
      nameError = 'A budget with this name already exists.';
    }

    const effectiveCurrency = current?.currency ?? currency;
    limitError = validateLimit(limit, effectiveCurrency) ?? undefined;
    if (nameError || limitError) {
      return;
    }

    let max: number;
    try {
      max = parseMinor(limit.trim(), currencyExponent(effectiveCurrency));
    } catch (failure) {
      limitError = failure instanceof Error ? failure.message : 'Enter a valid limit.';
      return;
    }

    saving = true;
    try {
      if (isCreate) {
        const created = await api.createBudget({
          name: normalizeBudgetName(budgetName),
          max,
          currency,
        });
        toasts.success('Budget created');
        onNavigate(budgetHref(created.name));
        return;
      }

      if (!current) {
        return;
      }
      const canonicalName = normalizeBudgetName(budgetName);
      const patch: { newName?: string; max?: number } = {};
      if (canonicalName !== current.name) {
        patch.newName = canonicalName;
      }
      if (!current.readOnly && max !== current.max) {
        patch.max = max;
      }

      if (patch.newName === undefined && patch.max === undefined) {
        onNavigate(budgetHref(current.name));
        return;
      }

      const updated = await api.updateBudget(current.name, patch, current.etag);
      toasts.success('Budget updated');
      onNavigate(budgetHref(updated.name));
    } catch (failure) {
      if (isStale(failure)) {
        const target = current?.name ?? name;
        toasts.error(STALE_MESSAGE);
        if (target) {
          await loadDetail(target);
        }
      } else if (failure instanceof ApiError && failure.code === 'conflict') {
        nameError = 'A budget with this name already exists.';
      } else {
        formError = errorMessage(failure);
      }
    } finally {
      saving = false;
    }
  }

  function openArchive(): void {
    archiveError = null;
    showArchive = true;
  }

  function closeArchive(): void {
    if (archiving) {
      return;
    }
    showArchive = false;
    archiveError = null;
  }

  async function confirmArchive(): Promise<void> {
    if (!detail || archiving) {
      return;
    }
    archiving = true;
    archiveError = null;
    try {
      await api.archiveBudget(detail.name, detail.etag);
      showArchive = false;
      toasts.success('Budget archived');
      onNavigate('/');
    } catch (failure) {
      if (isNotFound(failure)) {
        showArchive = false;
        toasts.error('That budget no longer exists.');
        onNavigate('/');
      } else if (isStale(failure)) {
        // Archive does not rewrite content, but if a proxy or future change
        // rejects the validator, refresh and keep the confirmation open.
        toasts.error(STALE_MESSAGE);
        await loadDetail(detail.name);
      } else {
        archiveError = errorMessage(failure);
      }
    } finally {
      archiving = false;
    }
  }
</script>

<section class="flex flex-col gap-xl" aria-label="Budget setup">
  {#if !isCreate && loading && !detail && !notFound && !loadError}
    <Card tone="filled" padding="lg" class="flex items-center justify-center py-2xl">
      <p role="status" class="font-body text-body-sm text-on-surface-variant">Loading budget…</p>
    </Card>
  {:else if !isCreate && notFound}
    <Card class="flex flex-col items-center gap-md py-3xl text-center">
      <h2 class="font-headline text-headline-lg-mobile text-on-surface">Budget not found</h2>
      <p class="max-w-xs font-body text-body-sm text-on-surface-variant text-pretty">
        No budget named <code class="break-all font-mono text-mono-sm">{name}</code> exists in the data
        directory.
      </p>
      <AppLink href="/" {onNavigate} class={primaryLink}>Back to budgets</AppLink>
    </Card>
  {:else if !isCreate && loadError}
    <ErrorBanner message={loadError} onRetry={() => void loadDetail(name ?? '')} />
  {:else}
    <Card class="flex flex-col gap-xl">
      <header class="flex flex-col gap-xs">
        <div class="flex items-center gap-sm text-primary">
          <Icon name={isCreate ? 'add' : 'tune'} size="sm" />
          <p class="font-mono text-mono-sm tabular-nums">
            {isCreate ? 'New budget' : 'Editing budget'}
          </p>
        </div>
        <h2 class="break-words font-headline text-title-md text-on-surface">{formTitle}</h2>
      </header>

      <form class="flex flex-col gap-xl" onsubmit={submit}>
        {#if formError}
          <ErrorBanner
            message={formError}
            title={isCreate ? 'Could not create budget' : 'Could not save budget'}
          />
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
          <CurrencyToggle
            value={currency}
            onSelect={selectCurrency}
            disabled={!isCreate || saving}
          />
          {#if !isCreate}
            <p class="font-body text-body-sm text-on-surface-variant">
              Currency is fixed after creation.
            </p>
          {/if}
        </div>

        <Field
          id="setup-limit"
          label="Preset budget limit"
          type="text"
          bind:value={limit}
          placeholder={limitPlaceholder}
          required
          disabled={saving || (!isCreate && readOnly)}
          error={limitError}
          hint={limitHint}
          prefix={limitPrefix}
          mono
          inputmode="decimal"
        />

        {#if !isCreate && readOnly}
          <p class="font-body text-body-sm text-on-surface-variant">
            {readOnlyLimitCopy}
          </p>
        {/if}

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
          {submitLabel}
        </Button>
      </form>
    </Card>

    {#if !isCreate && detail}
      <Card tone="error" padding="lg" class="flex flex-col gap-md">
        <div class="flex items-start gap-md">
          <Icon name="archive" class="mt-xs shrink-0" />
          <div class="flex flex-col gap-xs">
            <h2 class="font-headline text-title-md text-on-error-container">Danger zone</h2>
            <p class="font-body text-body-sm text-on-error-container/80 text-pretty">
              Archiving moves this budget to <code class="font-mono">data/archive/</code> and hides it
              from the app. The file is kept for backup.
            </p>
          </div>
        </div>
        <Button variant="danger" class="w-full" onclick={openArchive}>Archive budget</Button>
      </Card>
    {/if}

    <Modal
      open={showArchive}
      title="Archive budget?"
      description={detail
        ? `Archive "${detail.name}"? It will be removed from your active budgets and moved to the archive folder.`
        : undefined}
      onClose={closeArchive}
      initialFocus="#archive-cancel"
    >
      {#if archiveError}
        <ErrorBanner message={archiveError} title="Could not archive budget" />
      {/if}
      <div class="grid grid-cols-2 gap-sm">
        <Button id="archive-cancel" variant="secondary" onclick={closeArchive} disabled={archiving}>
          Cancel
        </Button>
        <Button variant="danger" onclick={confirmArchive} disabled={archiving}>
          {archiving ? 'Archiving…' : 'Archive'}
        </Button>
      </div>
    </Modal>
  {/if}
</section>
