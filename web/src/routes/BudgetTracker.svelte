<script lang="ts">
  import Card from '../lib/components/Card.svelte';

  interface Props {
    name: string;
  }

  let { name }: Props = $props();
</script>

<section class="flex flex-col gap-xl" aria-label="Budget tracker">
  <Card class="flex flex-col gap-md">
    <p class="font-mono text-mono-sm text-on-surface-variant tabular-nums">Budget tracker</p>
    <h2 class="break-words font-headline text-headline-lg-mobile text-on-surface">{name}</h2>
    <p class="font-body text-body-sm text-on-surface-variant text-pretty">
      The remaining balance, progress meter, expense form, and ledger will render here.
    </p>
  </Card>

  <Card tone="filled" padding="lg">
    <p class="font-label text-label-lg text-on-surface">Placeholder screen</p>
    <p class="mt-xs font-body text-body-sm text-on-surface-variant">
      Data loading and mutations arrive with the tracker screens.
    </p>
  </Card>
</section>
