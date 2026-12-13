<script lang="ts">
  import AppShell from './lib/components/AppShell.svelte';
  import ToastHost from './lib/components/ToastHost.svelte';
  import TopBar from './lib/components/TopBar.svelte';
  import { HistoryRouter, type Route } from './lib/router';
  import AllBudgets from './routes/AllBudgets.svelte';
  import BudgetSetup from './routes/BudgetSetup.svelte';
  import BudgetTracker from './routes/BudgetTracker.svelte';
  import NotFound from './routes/NotFound.svelte';

  const history = new HistoryRouter();
  let route = $state<Route>(history.current());
  let activeCount = $state(0);

  $effect(() => {
    return history.subscribe((next) => {
      route = next;
    });
  });

  function navigate(path: string): void {
    history.navigate(path);
  }
</script>

<AppShell>
  {#snippet topbar()}
    <TopBar {route} onNavigate={navigate} {activeCount} />
  {/snippet}

  {#if route.kind === 'all-budgets'}
    <AllBudgets onNavigate={navigate} onCountChange={(count) => (activeCount = count)} />
  {:else if route.kind === 'budget'}
    <BudgetTracker name={route.name} onNavigate={navigate} />
  {:else if route.kind === 'new-budget'}
    <BudgetSetup mode="create" onNavigate={navigate} />
  {:else if route.kind === 'edit-budget'}
    <BudgetSetup mode="edit" name={route.name} onNavigate={navigate} />
  {:else}
    <NotFound path={route.path} onNavigate={navigate} />
  {/if}
</AppShell>

<ToastHost />
