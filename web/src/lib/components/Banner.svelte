<script lang="ts">
  import type { Snippet } from 'svelte';
  import Icon, { type IconName } from './Icon.svelte';

  export type BannerTone = 'warning' | 'error' | 'info';

  interface Props {
    tone?: BannerTone;
    title?: string;
    icon?: IconName;
    class?: string;
    children: Snippet;
  }

  let { tone = 'info', title, icon, class: className = '', children }: Props = $props();

  const toneClasses: Record<BannerTone, string> = {
    warning: 'bg-surface-container-high text-on-surface border-outline-variant',
    error: 'bg-error-container text-on-error-container border-error/30',
    info: 'bg-surface-container-low text-on-surface-variant border-outline-variant',
  };

  const defaultIcon: Record<BannerTone, IconName> = {
    warning: 'info',
    error: 'info',
    info: 'info',
  };
</script>

<div
  role={tone === 'error' ? 'alert' : undefined}
  class="flex items-start gap-md rounded-md border p-md {toneClasses[tone]} {className}"
>
  <Icon
    name={icon ?? defaultIcon[tone]}
    size="md"
    class="mt-xs {tone === 'warning' ? 'text-error' : ''}"
  />
  <div class="flex min-w-0 flex-1 flex-col gap-xs">
    {#if title}
      <p class="font-label text-label-lg tabular-nums">{title}</p>
    {/if}
    <div class="font-body text-body-sm text-pretty">
      {@render children()}
    </div>
  </div>
</div>
