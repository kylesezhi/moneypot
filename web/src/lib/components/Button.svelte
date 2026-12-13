<script lang="ts">
  import type { Snippet } from 'svelte';
  import type { HTMLButtonAttributes } from 'svelte/elements';

  export type ButtonVariant = 'primary' | 'secondary' | 'danger';

  interface Props extends Omit<HTMLButtonAttributes, 'class'> {
    variant?: ButtonVariant;
    class?: string;
    children: Snippet;
  }

  let {
    variant = 'primary',
    type = 'button',
    class: className = '',
    children,
    ...rest
  }: Props = $props();

  const variantClasses: Record<ButtonVariant, string> = {
    primary: 'bg-primary text-on-primary hover:bg-primary-container',
    secondary: 'bg-secondary-container text-on-secondary-container hover:bg-surface-container-high',
    danger: 'bg-error text-on-error hover:opacity-90',
  };
</script>

<button
  {type}
  class="inline-flex min-h-11 items-center justify-center gap-sm rounded-full px-xl py-md font-label text-label-lg transition-colors duration-state-change ease-state-change focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-primary focus-visible:ring-offset-2 active:scale-[0.98] disabled:pointer-events-none disabled:opacity-50 {variantClasses[
    variant
  ]} {className}"
  {...rest}
>
  {@render children()}
</button>
