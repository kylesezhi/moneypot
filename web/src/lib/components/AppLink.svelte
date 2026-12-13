<script lang="ts">
  import type { Snippet } from 'svelte';

  interface Props {
    href: string;
    onNavigate: (path: string) => void;
    label?: string;
    class?: string;
    children: Snippet;
  }

  let { href, onNavigate, label, class: className = '', children }: Props = $props();

  function handleClick(event: MouseEvent): void {
    if (
      event.defaultPrevented ||
      event.button !== 0 ||
      event.metaKey ||
      event.ctrlKey ||
      event.shiftKey ||
      event.altKey
    ) {
      return;
    }
    event.preventDefault();
    onNavigate(href);
  }
</script>

<a {href} aria-label={label} onclick={handleClick} class={className}>
  {@render children()}
</a>
