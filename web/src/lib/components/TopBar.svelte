<script lang="ts">
  import { budgetHref, editBudgetHref, type Route } from '../router';
  import AppLink from './AppLink.svelte';
  import Icon from './Icon.svelte';

  interface Props {
    route: Route;
    onNavigate: (path: string) => void;
    activeCount?: number;
  }

  let { route, onNavigate, activeCount = 0 }: Props = $props();

  const activeLabel = $derived(`${activeCount} active ${activeCount === 1 ? 'budget' : 'budgets'}`);

  const primaryLink =
    'inline-flex min-h-11 shrink-0 items-center justify-center gap-xs rounded-full bg-primary px-lg py-sm font-label text-label-lg text-on-primary transition-colors duration-state-change ease-state-change hover:bg-primary-container focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-primary focus-visible:ring-offset-2 active:scale-[0.98]';
  const secondaryLink =
    'inline-flex min-h-11 shrink-0 items-center justify-center gap-xs rounded-full bg-secondary-container px-lg py-sm font-label text-label-lg text-on-secondary-container transition-colors duration-state-change ease-state-change hover:bg-surface-container-high focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-primary';
  const iconLink =
    'inline-flex h-11 w-11 shrink-0 items-center justify-center rounded-full bg-surface-container-low text-on-surface transition-colors duration-state-change ease-state-change hover:bg-surface-container focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-primary';
</script>

{#if route.kind === 'all-budgets'}
  <div class="flex min-w-0 flex-col gap-xs">
    <h1 class="font-headline text-headline-lg-mobile text-on-surface">Budgets</h1>
    <p class="font-body text-body-sm text-on-surface-variant tabular-nums">{activeLabel}</p>
  </div>
  <AppLink href="/new" {onNavigate} class={primaryLink}>
    <Icon name="add" size="sm" />
    New budget
  </AppLink>
{:else if route.kind === 'budget'}
  <div class="flex min-w-0 flex-col gap-xs">
    <h1 class="truncate font-headline text-headline-lg-mobile text-on-surface">{route.name}</h1>
    <p class="font-body text-body-sm text-on-surface-variant">Budget tracker</p>
  </div>
  <AppLink href={editBudgetHref(route.name)} {onNavigate} class={secondaryLink}>
    <Icon name="tune" size="sm" />
    Edit limit
  </AppLink>
{:else if route.kind === 'new-budget' || route.kind === 'edit-budget'}
  <div class="flex min-w-0 items-center gap-md">
    <AppLink
      href={route.kind === 'new-budget' ? '/' : budgetHref(route.name)}
      {onNavigate}
      label={route.kind === 'new-budget' ? 'Back to budgets' : 'Back to budget tracker'}
      class={iconLink}
    >
      <Icon name="arrow_back" />
    </AppLink>
    <div class="flex min-w-0 flex-col gap-xs">
      <h1 class="font-headline text-headline-lg-mobile text-on-surface">Budget setup</h1>
      <p class="truncate font-body text-body-sm text-on-surface-variant">
        {route.kind === 'new-budget'
          ? 'Set the spending limit for this trip or project'
          : 'Update the limit or rename this budget'}
      </p>
    </div>
  </div>
{:else}
  <div class="flex min-w-0 flex-col gap-xs">
    <h1 class="font-headline text-headline-lg-mobile text-on-surface">Not found</h1>
    <p class="font-body text-body-sm text-on-surface-variant">That page does not exist.</p>
  </div>
{/if}
