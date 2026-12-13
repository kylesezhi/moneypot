<script lang="ts">
  import AppLink from '../lib/components/AppLink.svelte';
  import Card from '../lib/components/Card.svelte';
  import Icon from '../lib/components/Icon.svelte';
  import { budgetHref } from '../lib/router';

  interface Props {
    mode: 'create' | 'edit';
    name?: string;
    onNavigate: (path: string) => void;
  }

  let { mode, name, onNavigate }: Props = $props();

  const cancelHref = $derived(mode === 'create' || !name ? '/' : budgetHref(name));
  const secondaryLink =
    'inline-flex min-h-11 items-center justify-center gap-xs rounded-full bg-secondary-container px-lg py-sm font-label text-label-lg text-on-secondary-container transition-colors duration-state-change ease-state-change hover:bg-surface-container-high focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-primary';
</script>

<section class="flex flex-col gap-xl" aria-label="Budget setup">
  <Card class="flex flex-col gap-md">
    <div class="flex items-center gap-sm text-primary">
      <Icon name={mode === 'create' ? 'add' : 'tune'} size="sm" />
      <p class="font-mono text-mono-sm tabular-nums">
        {mode === 'create' ? 'New budget' : 'Editing budget'}
      </p>
    </div>
    <h2 class="break-words font-headline text-title-md text-on-surface">
      {mode === 'create' ? 'Create a budget' : name}
    </h2>
    <p class="font-body text-body-sm text-on-surface-variant text-pretty">
      The name, currency, and limit form will render here.
    </p>
    <div>
      <AppLink href={cancelHref} {onNavigate} class={secondaryLink}>Cancel</AppLink>
    </div>
  </Card>
</section>
