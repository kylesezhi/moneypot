<script lang="ts">
  interface Props {
    percentUsed: number;
    overBudget?: boolean;
    label?: string;
    class?: string;
  }

  let {
    percentUsed,
    overBudget = false,
    label = 'Budget used',
    class: className = '',
  }: Props = $props();

  const clamped = $derived(Math.min(100, Math.max(0, percentUsed)));
  const displayPercent = $derived(Math.max(0, Math.round(percentUsed)));
  const valueText = $derived(`${displayPercent}% used${overBudget ? ', over budget' : ''}`);
</script>

<div
  class="h-2 w-full overflow-hidden rounded-full bg-surface-container {className}"
  role="progressbar"
  aria-label={label}
  aria-valuemin="0"
  aria-valuemax="100"
  aria-valuenow={clamped}
  aria-valuetext={valueText}
>
  <div
    class="h-full rounded-full transition-[width] duration-meter-fill ease-meter-fill motion-reduce:transition-none {overBudget
      ? 'bg-error'
      : 'bg-primary'}"
    style:width="{clamped}%"
  ></div>
</div>
