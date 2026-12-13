<script lang="ts">
  import type { Currency } from '../types';

  export type CurrencyOption = { value: Currency; label: string };

  interface Props {
    value: Currency;
    onSelect?: (value: Currency) => void;
    disabled?: boolean;
    class?: string;
  }

  let { value, onSelect, disabled = false, class: className = '' }: Props = $props();

  const options: CurrencyOption[] = [
    { value: 'USD', label: 'USD ($)' },
    { value: 'CLP', label: 'CLP ($)' },
  ];
</script>

<div
  class="grid grid-cols-2 gap-xs rounded-full bg-surface-container p-xs {className}"
  role="group"
  aria-label="Budget currency"
>
  {#each options as option (option.value)}
    <button
      type="button"
      aria-pressed={value === option.value}
      {disabled}
      onclick={() => onSelect?.(option.value)}
      class="min-h-11 rounded-full px-md py-sm font-label text-label-lg transition-colors duration-state-change ease-state-change focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-primary disabled:pointer-events-none disabled:opacity-50 {value ===
      option.value
        ? 'bg-primary text-on-primary'
        : 'bg-transparent text-on-surface-variant hover:text-on-surface'}"
    >
      {option.label}
    </button>
  {/each}
</div>
