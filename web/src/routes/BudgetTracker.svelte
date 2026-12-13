<script lang="ts">
  import { api } from '../lib/api';
  import AppLink from '../lib/components/AppLink.svelte';
  import Banner from '../lib/components/Banner.svelte';
  import Button from '../lib/components/Button.svelte';
  import Card from '../lib/components/Card.svelte';
  import ErrorBanner from '../lib/components/ErrorBanner.svelte';
  import Field from '../lib/components/Field.svelte';
  import Icon from '../lib/components/Icon.svelte';
  import Modal from '../lib/components/Modal.svelte';
  import OverBudgetAlert from '../lib/components/OverBudgetAlert.svelte';
  import ProgressMeter from '../lib/components/ProgressMeter.svelte';
  import WarningBanner from '../lib/components/WarningBanner.svelte';
  import { formatDateLabel, isValidIsoDate, todayIso } from '../lib/dates';
  import { STALE_MESSAGE, errorMessage, isNotFound, isStale } from '../lib/errors';
  import { formatMinor, minorToDecimal, parseCost } from '../lib/money';
  import { toasts } from '../lib/toasts.svelte';
  import type { BudgetDetail, Entry } from '../lib/types';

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

  let description = $state('');
  let date = $state(todayIso());
  let cost = $state('');
  let descriptionError = $state<string | undefined>();
  let dateError = $state<string | undefined>();
  let costError = $state<string | undefined>();
  let formError = $state<string | null>(null);
  let saving = $state(false);

  let editing = $state<Entry | null>(null);
  let editNote = $state('');
  let editDate = $state('');
  let editAmount = $state('');
  let editNoteError = $state<string | undefined>();
  let editDateError = $state<string | undefined>();
  let editAmountError = $state<string | undefined>();
  let editError = $state<string | null>(null);
  let savingEdit = $state(false);

  let pendingDelete = $state<Entry | null>(null);
  let deleting = $state(false);
  let deleteError = $state<string | null>(null);

  const readOnly = $derived(detail?.readOnly ?? false);
  const sortedEntries = $derived(
    detail
      ? [...detail.entries].sort((a, b) => b.date.localeCompare(a.date) || b.index - a.index)
      : [],
  );
  const canSubmit = $derived(
    !readOnly && !saving && description.trim().length > 0 && date !== '' && cost.trim() !== '',
  );
  const costPrefix = $derived(detail?.currency === 'CLP' ? 'CLP $' : '$');
  const costPlaceholder = $derived(detail?.currency === 'CLP' ? '0' : '0.00');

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

  async function submitExpense(event: SubmitEvent): Promise<void> {
    event.preventDefault();
    if (!detail || !canSubmit) {
      return;
    }

    descriptionError = description.trim() ? undefined : 'Description is required.';
    dateError = isValidIsoDate(date) ? undefined : 'Enter a valid date.';
    costError = undefined;
    formError = null;

    let amount = 0;
    try {
      amount = -parseCost(cost, detail.currency);
    } catch (failure) {
      costError = failure instanceof Error ? failure.message : 'Enter a valid cost.';
    }

    if (descriptionError || dateError || costError) {
      return;
    }

    saving = true;
    const budgetName = detail.name;
    try {
      detail = await api.addEntry(
        budgetName,
        { date, amount, note: description.trim() },
        detail.etag,
      );
      description = '';
      cost = '';
      toasts.success('Expense added');
    } catch (failure) {
      if (isStale(failure)) {
        // Someone changed the file after this screen loaded it. Keep the typed
        // values, but drop the rejected write and show the latest file.
        toasts.error(STALE_MESSAGE);
        await load(budgetName);
      } else {
        formError = errorMessage(failure);
      }
    } finally {
      saving = false;
    }
  }

  function openEdit(entry: Entry): void {
    if (!detail || readOnly) {
      return;
    }
    editing = entry;
    editNote = entry.note;
    editDate = entry.date;
    editAmount = minorToDecimal(entry.amount, detail.currency);
    editNoteError = undefined;
    editDateError = undefined;
    editAmountError = undefined;
    editError = null;
  }

  function closeEdit(): void {
    editing = null;
    editError = null;
  }

  async function saveEdit(event: SubmitEvent): Promise<void> {
    event.preventDefault();
    const current = editing;
    if (!current || !detail || savingEdit) {
      return;
    }

    editNoteError =
      editNote.trim().length > 500 ? 'Description must be 500 characters or less.' : undefined;
    editDateError = isValidIsoDate(editDate) ? undefined : 'Enter a valid date.';
    editAmountError = undefined;
    editError = null;

    let amount = 0;
    try {
      const magnitude = parseCost(editAmount, detail.currency);
      amount = current.amount < 0 ? -magnitude : magnitude;
    } catch (failure) {
      editAmountError = failure instanceof Error ? failure.message : 'Enter a valid cost.';
    }

    if (editNoteError || editDateError || editAmountError) {
      return;
    }

    savingEdit = true;
    const budgetName = detail.name;
    const etag = detail.etag;
    try {
      detail = await api.updateEntry(
        budgetName,
        current.index,
        { date: editDate, amount, note: editNote.trim() },
        etag,
      );
      editing = null;
      toasts.success('Expense updated');
    } catch (failure) {
      if (isStale(failure)) {
        // The row may have moved or changed on disk; close the stale draft and
        // refresh rather than retrying against the old index/etag.
        editing = null;
        toasts.error(STALE_MESSAGE);
        await load(budgetName);
      } else {
        editError = errorMessage(failure);
      }
    } finally {
      savingEdit = false;
    }
  }

  function openDelete(entry: Entry): void {
    if (!detail || readOnly) {
      return;
    }
    pendingDelete = entry;
    deleteError = null;
  }

  function closeDelete(): void {
    pendingDelete = null;
    deleteError = null;
  }

  async function confirmDelete(): Promise<void> {
    const current = pendingDelete;
    const budget = detail;
    if (!current || !budget || deleting) {
      return;
    }

    deleting = true;
    deleteError = null;
    try {
      await api.deleteEntry(budget.name, current.index, budget.etag);
      pendingDelete = null;
      toasts.success('Expense deleted');
      await load(budget.name);
    } catch (failure) {
      if (isStale(failure)) {
        pendingDelete = null;
        toasts.error(STALE_MESSAGE);
        await load(budget.name);
      } else {
        deleteError = errorMessage(failure);
      }
    } finally {
      deleting = false;
    }
  }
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
    {:else if detail.readOnly}
      <Banner tone="warning" title="This budget is read-only">
        <p>
          This file cannot be parsed cleanly, so editing is blocked. Fix it by hand, then reload.
        </p>
      </Banner>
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

    <section aria-label="Record an expense">
      <Card class="flex flex-col gap-lg">
        <header class="flex flex-col gap-xs">
          <h2 class="font-headline text-title-md text-on-surface">Record expense</h2>
          {#if readOnly}
            <p class="font-body text-body-sm text-on-surface-variant">
              Editing is disabled until the file is fixed.
            </p>
          {/if}
        </header>

        <form class="flex flex-col gap-md" onsubmit={submitExpense}>
          {#if formError}
            <ErrorBanner message={formError} title="Could not add expense" />
          {/if}

          <Field
            id="expense-description"
            label="Description"
            bind:value={description}
            placeholder="Dinner menus"
            required
            disabled={readOnly || saving}
            error={descriptionError}
            maxlength={500}
            autocomplete="off"
          />

          <div class="grid grid-cols-2 gap-md">
            <Field
              id="expense-date"
              label="Date"
              type="date"
              bind:value={date}
              required
              disabled={readOnly || saving}
              error={dateError}
              inputClass="font-mono text-mono-sm tabular-nums"
            />

            <Field
              id="expense-cost"
              label="Cost"
              type="text"
              bind:value={cost}
              placeholder={costPlaceholder}
              required
              disabled={readOnly || saving}
              error={costError}
              prefix={costPrefix}
              mono
              inputmode="decimal"
            />
          </div>

          <Button type="submit" class="w-full" disabled={!canSubmit}>
            <Icon name="add" size="sm" />
            {saving ? 'Adding…' : 'Add expense'}
          </Button>
        </form>
      </Card>
    </section>

    <section aria-label="Recorded expenses" class="flex flex-col gap-md">
      <div class="flex items-center justify-between gap-sm">
        <h2 class="font-headline text-title-md text-on-surface">Expenses</h2>
        <span class="font-mono text-mono-sm text-on-surface-variant tabular-nums">
          {`${detail.entries.length} ${detail.entries.length === 1 ? 'item' : 'items'}`}
        </span>
      </div>

      {#if sortedEntries.length === 0}
        <Card tone="filled" padding="lg">
          <p class="font-body text-body-sm text-on-surface-variant">
            No expenses recorded yet. Add the first one above.
          </p>
        </Card>
      {:else}
        <ul class="flex flex-col gap-sm">
          {#each sortedEntries as entry (entry.index)}
            <li
              class="flex items-center justify-between gap-md rounded-md bg-surface-container-lowest px-lg py-md"
            >
              <button
                type="button"
                onclick={() => openEdit(entry)}
                disabled={readOnly}
                class="flex min-h-11 min-w-0 flex-1 items-center text-left focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-primary disabled:cursor-not-allowed disabled:opacity-60"
                aria-label={`Edit ${entry.note || 'expense'}`}
              >
                <span class="flex min-w-0 flex-col gap-xs">
                  <span class="truncate font-body text-body-md font-medium text-on-surface">
                    {entry.note || 'No description'}
                  </span>
                  <span class="font-mono text-mono-sm text-on-surface-variant tabular-nums">
                    {formatDateLabel(entry.date)}
                  </span>
                </span>
              </button>

              <div class="flex shrink-0 items-center gap-sm">
                <span class="font-mono text-mono-lg text-on-surface tabular-nums">
                  {formatMinor(entry.amount, detail.currency)}
                </span>
                <button
                  type="button"
                  onclick={() => openDelete(entry)}
                  disabled={readOnly}
                  aria-label={`Remove ${entry.note || 'expense'}`}
                  class="inline-flex h-11 w-11 items-center justify-center rounded-full text-on-surface-variant transition-colors duration-state-change ease-state-change hover:bg-surface-container focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-primary disabled:cursor-not-allowed disabled:opacity-60"
                >
                  <Icon name="close" size="sm" />
                </button>
              </div>
            </li>
          {/each}
        </ul>
      {/if}
    </section>

    <Modal
      open={editing !== null}
      title="Edit expense"
      description="Update the description, date, or cost."
      onClose={closeEdit}
      initialFocus="#edit-note"
    >
      <form class="flex flex-col gap-lg" onsubmit={saveEdit}>
        {#if editError}
          <ErrorBanner message={editError} title="Could not save expense" />
        {/if}

        <Field
          id="edit-note"
          label="Description"
          bind:value={editNote}
          disabled={savingEdit}
          error={editNoteError}
          maxlength={500}
          autocomplete="off"
        />

        <div class="grid grid-cols-2 gap-md">
          <Field
            id="edit-date"
            label="Date"
            type="date"
            bind:value={editDate}
            required
            disabled={savingEdit}
            error={editDateError}
            inputClass="font-mono text-mono-sm tabular-nums"
          />

          <Field
            id="edit-amount"
            label="Cost"
            type="text"
            bind:value={editAmount}
            required
            disabled={savingEdit}
            error={editAmountError}
            prefix={costPrefix}
            mono
            inputmode="decimal"
          />
        </div>

        <div class="grid grid-cols-2 gap-sm">
          <Button variant="secondary" onclick={closeEdit} disabled={savingEdit}>Cancel</Button>
          <Button type="submit" disabled={savingEdit}>
            {savingEdit ? 'Saving…' : 'Save'}
          </Button>
        </div>
      </form>
    </Modal>

    <Modal
      open={pendingDelete !== null}
      title="Delete expense?"
      description={pendingDelete
        ? `Remove "${pendingDelete.note || 'this expense'}" (${formatMinor(
            Math.abs(pendingDelete.amount),
            detail.currency,
          )}) from your expenses?`
        : undefined}
      onClose={closeDelete}
      initialFocus="#delete-cancel"
    >
      {#if deleteError}
        <ErrorBanner message={deleteError} title="Could not delete expense" />
      {/if}

      <div class="grid grid-cols-2 gap-sm">
        <Button id="delete-cancel" variant="secondary" onclick={closeDelete} disabled={deleting}>
          Cancel
        </Button>
        <Button variant="danger" onclick={confirmDelete} disabled={deleting}>
          {deleting ? 'Deleting…' : 'Delete'}
        </Button>
      </div>
    </Modal>
  {/if}
</section>
