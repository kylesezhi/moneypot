<script module lang="ts">
  export type IconName = 'add' | 'close' | 'tune' | 'arrow_back' | 'info' | 'archive' | 'delete';

  export type IconSize = 'sm' | 'md' | 'lg';
</script>

<script lang="ts">
  let {
    name,
    size = 'md',
    label,
    class: className = '',
  }: {
    name: IconName;
    size?: IconSize;
    label?: string;
    class?: string;
  } = $props();

  const sizeClasses: Record<IconSize, string> = {
    sm: 'h-4 w-4',
    md: 'h-5 w-5',
    lg: 'h-6 w-6',
  };
</script>

<svg
  class="{sizeClasses[size]} shrink-0 {className}"
  viewBox="0 0 24 24"
  fill="none"
  stroke="currentColor"
  stroke-width="1.8"
  stroke-linecap="round"
  stroke-linejoin="round"
  role={label ? 'img' : undefined}
  aria-label={label}
  aria-hidden={label ? undefined : true}
  focusable="false"
>
  {#if name === 'add'}
    <path d="M12 5v14M5 12h14" />
  {:else if name === 'close'}
    <path d="M6 6l12 12M18 6L6 18" />
  {:else if name === 'tune'}
    <path d="M4 7h9M17 7h3M4 17h3M11 17h9" />
    <circle cx="15" cy="7" r="2" />
    <circle cx="9" cy="17" r="2" />
  {:else if name === 'arrow_back'}
    <path d="M19 12H5M12 19l-7-7 7-7" />
  {:else if name === 'info'}
    <circle cx="12" cy="12" r="9" />
    <path d="M12 11v5M12 7.75v.01" />
  {:else if name === 'archive'}
    <path d="M4 7h16v12H4zM4 7l1.5-3h13L20 7M10 12h4" />
  {:else if name === 'delete'}
    <path d="M4 7h16M9 7V4h6v3M6 7l1 13h10l1-13M10 11v5M14 11v5" />
  {/if}
</svg>
