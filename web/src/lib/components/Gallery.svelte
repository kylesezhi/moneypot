<script lang="ts">
  import type { Currency } from '../types';
  import { toasts } from '../toasts.svelte';
  import Button from './Button.svelte';
  import Card from './Card.svelte';
  import CurrencyToggle from './CurrencyToggle.svelte';
  import ErrorBanner from './ErrorBanner.svelte';
  import Field from './Field.svelte';
  import Icon from './Icon.svelte';
  import OverBudgetAlert from './OverBudgetAlert.svelte';
  import ProgressMeter from './ProgressMeter.svelte';
  import WarningBanner from './WarningBanner.svelte';

  let name = $state('Dinner Party');
  let limit = $state('1250.00');
  let date = $state('2026-12-12');
  let currency = $state<Currency>('USD');

  function selectCurrency(next: Currency) {
    currency = next;
    limit = next === 'CLP' ? '1250000' : '1250.00';
  }
</script>

<section class="flex flex-col gap-lg" aria-labelledby="gallery-title">
  <h2 id="gallery-title" class="font-headline text-headline-lg-mobile text-on-surface">
    Component gallery
  </h2>

  <Card>
    <h3 class="font-headline text-title-md text-on-surface">Buttons</h3>
    <div class="mt-md flex flex-wrap items-center gap-sm">
      <Button onclick={() => toasts.success('Budget saved.')}>
        <Icon name="add" size="sm" />
        Primary
      </Button>
      <Button variant="secondary" onclick={() => toasts.success('Budget saved.')}>
        <Icon name="tune" size="sm" />
        Secondary
      </Button>
      <Button variant="danger" onclick={() => toasts.error('Could not load budgets.')}>
        <Icon name="delete" size="sm" />
        Danger
      </Button>
      <Button disabled>Disabled</Button>
      <Button variant="danger" disabled>Disabled danger</Button>
    </div>
  </Card>

  <Card tone="filled" padding="lg">
    <h3 class="font-headline text-title-md text-on-surface">Filled card</h3>
    <p class="mt-xs font-body text-body-sm text-on-surface-variant">
      Filled surfaces hold supporting content like the soft limit note.
    </p>
  </Card>

  <Card tone="error" padding="md">
    <p class="font-label text-label-lg">Error card</p>
    <p class="mt-xs font-body text-body-sm">Used for over-budget and warning banners.</p>
  </Card>

  <Card>
    <h3 class="font-headline text-title-md text-on-surface">Fields</h3>
    <div class="mt-md flex flex-col gap-lg">
      <Field
        id="gallery-name"
        label="Trip or project name"
        bind:value={name}
        placeholder="Kyoto 5-Day Trip"
        hint="Names are unique, ignoring case."
      />
      <Field
        id="gallery-date"
        label="Date"
        type="date"
        bind:value={date}
        mono
        inputClass="text-mono-sm"
      />
      <Field
        id="gallery-limit"
        label="Preset budget limit"
        bind:value={limit}
        prefix={currency === 'CLP' ? 'CLP $' : '$'}
        inputmode="decimal"
        step={currency === 'CLP' ? '1' : '0.01'}
        mono
      />
      <Field
        id="gallery-error"
        label="Limit with error"
        value="1.234"
        prefix="$"
        inputmode="decimal"
        mono
        error="Enter at most 2 decimal places."
      />
      <Field
        id="gallery-disabled"
        label="Disabled field"
        value="Locked"
        disabled
        hint="Currency cannot change after creation."
      />
    </div>
  </Card>

  <Card>
    <h3 class="font-headline text-title-md text-on-surface">Currency toggle</h3>
    <div class="mt-md">
      <CurrencyToggle value={currency} onSelect={selectCurrency} />
    </div>
    <p class="mt-sm font-mono text-mono-sm text-on-surface-variant">
      Selected: {currency} · exponent {currency === 'CLP' ? 0 : 2}
    </p>
  </Card>

  <Card>
    <h3 class="font-headline text-title-md text-on-surface">Progress meter</h3>
    <div class="mt-md flex flex-col gap-md">
      {#each [{ percent: 0, over: false }, { percent: 50, over: false }, { percent: 100, over: false }, { percent: 120, over: true }] as state (state.percent)}
        <div class="flex flex-col gap-xs">
          <p class="font-mono text-mono-sm text-on-surface-variant">
            {state.percent}%{state.over ? ' · over budget' : ''}
          </p>
          <ProgressMeter percentUsed={state.percent} overBudget={state.over} />
        </div>
      {/each}
    </div>
  </Card>

  <WarningBanner
    warnings={[
      { line: 7, message: 'invalid date' },
      { line: 9, message: 'unknown header key "ideal"' },
    ]}
  />

  <ErrorBanner
    message="Could not reach the server."
    onRetry={() => toasts.success('Trying again…')}
  />

  <OverBudgetAlert amount={8500} currency="USD" />
</section>
