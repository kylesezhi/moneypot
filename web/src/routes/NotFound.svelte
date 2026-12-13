<script lang="ts">
  import AppLink from '../lib/components/AppLink.svelte';
  import Card from '../lib/components/Card.svelte';
  import Icon from '../lib/components/Icon.svelte';

  interface Props {
    path: string;
    onNavigate: (path: string) => void;
  }

  let { path, onNavigate }: Props = $props();

  const primaryLink =
    'inline-flex min-h-11 items-center justify-center gap-xs rounded-full bg-primary px-xl py-md font-label text-label-lg text-on-primary transition-colors duration-state-change ease-state-change hover:bg-primary-container focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-primary focus-visible:ring-offset-2 active:scale-[0.98]';
</script>

<section class="flex flex-col gap-md" aria-label="Not found">
  <Card class="flex flex-col items-center gap-md py-3xl text-center">
    <Icon name="info" size="lg" class="text-error" />
    <h2 class="font-headline text-headline-lg-mobile text-on-surface">Page not found</h2>
    <p class="max-w-xs font-body text-body-sm text-on-surface-variant text-pretty">
      No page matches <code class="break-all font-mono text-mono-sm text-on-surface">{path}</code>.
    </p>
    <AppLink href="/" {onNavigate} class={primaryLink}>Back to budgets</AppLink>
  </Card>
</section>
