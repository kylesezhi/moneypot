<script lang="ts">
  import AppLink from '../lib/components/AppLink.svelte';
  import Card from '../lib/components/Card.svelte';
  import Icon from '../lib/components/Icon.svelte';

  interface Props {
    onNavigate: (path: string) => void;
  }

  let { onNavigate }: Props = $props();

  const primaryLink =
    'inline-flex min-h-11 items-center justify-center gap-xs rounded-full bg-primary px-xl py-md font-label text-label-lg text-on-primary transition-colors duration-state-change ease-state-change hover:bg-primary-container focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-primary focus-visible:ring-offset-2 active:scale-[0.98]';
</script>

<section class="flex flex-col gap-md" aria-label="All budgets">
  <Card class="flex flex-col items-center gap-md py-3xl text-center">
    <Icon name="info" size="lg" class="text-primary" />
    <h2 class="font-headline text-headline-lg-mobile text-on-surface">No budgets yet</h2>
    <p class="max-w-xs font-body text-body-sm text-on-surface-variant text-pretty">
      Create a budget to start tracking spending against a soft limit.
    </p>
    <AppLink href="/new" {onNavigate} class={primaryLink}>New budget</AppLink>
  </Card>
</section>
