<script lang="ts">
  import type { Snippet } from 'svelte';

  export type CardTone = 'elevated' | 'filled' | 'error';
  export type CardPadding = 'none' | 'sm' | 'md' | 'lg' | 'xl';

  interface Props {
    tone?: CardTone;
    padding?: CardPadding;
    class?: string;
    children: Snippet;
  }

  let { tone = 'elevated', padding = 'xl', class: className = '', children }: Props = $props();

  const toneClasses: Record<CardTone, string> = {
    elevated: 'bg-surface-container-lowest text-on-surface',
    filled: 'bg-surface-container-low text-on-surface',
    error: 'bg-error-container text-on-error-container',
  };

  const paddingClasses: Record<CardPadding, string> = {
    none: '',
    sm: 'p-sm',
    md: 'p-md',
    lg: 'p-lg',
    xl: 'p-xl',
  };
</script>

<article class="rounded-xl {toneClasses[tone]} {paddingClasses[padding]} {className}">
  {@render children()}
</article>
