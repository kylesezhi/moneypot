<script lang="ts">
  import type { FullAutoFill } from 'svelte/elements';

  export type FieldType = 'text' | 'date' | 'number';

  interface Props {
    id: string;
    label: string;
    value?: string;
    type?: FieldType;
    placeholder?: string;
    required?: boolean;
    disabled?: boolean;
    error?: string;
    hint?: string;
    prefix?: string;
    mono?: boolean;
    inputmode?: 'text' | 'decimal' | 'numeric';
    step?: string;
    min?: string;
    max?: string;
    autocomplete?: FullAutoFill;
    maxlength?: number;
    class?: string;
    inputClass?: string;
  }

  let {
    id,
    label,
    value = $bindable(''),
    type = 'text',
    placeholder,
    required = false,
    disabled = false,
    error,
    hint,
    prefix,
    mono = false,
    inputmode,
    step,
    min,
    max,
    autocomplete,
    maxlength,
    class: className = '',
    inputClass = '',
  }: Props = $props();

  const messageId = $derived(error ? `${id}-error` : hint ? `${id}-hint` : undefined);
  const inputPadding = $derived(prefix ? 'pl-0 pr-sm' : 'px-lg');
  const typography = $derived(
    mono ? 'font-mono text-mono-lg tabular-nums' : 'font-body text-body-md',
  );
</script>

<div class="flex w-full flex-col gap-xs {className}">
  <label for={id} class="font-label text-label-sm text-on-surface-variant">{label}</label>
  <div
    class="flex w-full items-center rounded-md border bg-surface-container focus-within:border-primary focus-within:ring-1 focus-within:ring-primary {error
      ? 'border-error'
      : 'border-outline-variant'} {disabled ? 'opacity-60' : ''}"
  >
    {#if prefix}
      <label
        for={id}
        aria-hidden="true"
        class="shrink-0 cursor-text pl-lg pr-xs font-mono text-mono-lg text-on-surface-variant"
      >
        {prefix}
      </label>
    {/if}
    <input
      {id}
      {type}
      bind:value
      {placeholder}
      {required}
      {disabled}
      {inputmode}
      {step}
      {min}
      {max}
      {autocomplete}
      {maxlength}
      aria-invalid={error ? 'true' : undefined}
      aria-describedby={messageId}
      class="w-full min-w-0 rounded-md border-0 bg-transparent py-md text-on-surface placeholder:text-on-surface-variant focus:border-transparent focus:ring-0 focus:outline-none {inputPadding} {typography} {inputClass}"
    />
  </div>
  {#if error}
    <p id="{id}-error" role="alert" class="font-body text-body-sm text-error">{error}</p>
  {:else if hint}
    <p id="{id}-hint" class="font-body text-body-sm text-on-surface-variant">{hint}</p>
  {/if}
</div>
