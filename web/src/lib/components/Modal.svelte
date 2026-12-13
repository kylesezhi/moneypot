<script lang="ts">
  import type { Snippet } from 'svelte';
  import { modalFocus } from '../actions/modalFocus';
  import Icon from './Icon.svelte';

  interface Props {
    open: boolean;
    title: string;
    onClose: () => void;
    description?: string;
    closeLabel?: string;
    initialFocus?: string;
    class?: string;
    children: Snippet;
  }

  let {
    open,
    title,
    onClose,
    description,
    closeLabel = 'Close dialog',
    initialFocus,
    class: className = '',
    children,
  }: Props = $props();

  const baseId = $props.id();
  const titleId = `${baseId}-title`;
  const descriptionId = `${baseId}-description`;
</script>

{#if open}
  <div
    class="fixed inset-0 z-50 flex items-center justify-center px-xl pb-[calc(1.25rem+env(safe-area-inset-bottom))] pt-[calc(1.25rem+env(safe-area-inset-top))]"
  >
    <button
      type="button"
      tabindex="-1"
      aria-label={closeLabel}
      onclick={onClose}
      class="absolute inset-0 h-full w-full cursor-default bg-on-surface/40"
    ></button>

    <div
      use:modalFocus={{ onClose, initialFocus }}
      role="dialog"
      aria-modal="true"
      aria-labelledby={titleId}
      aria-describedby={description ? descriptionId : undefined}
      tabindex="-1"
      class="relative z-10 flex max-h-full w-full max-w-xs flex-col gap-lg overflow-y-auto rounded-xl bg-surface-container-lowest p-xl text-on-surface shadow-xl focus:outline-none {className}"
    >
      <div class="flex items-start justify-between gap-md">
        <div class="flex min-w-0 flex-col gap-xs">
          <h2 id={titleId} class="font-headline text-title-md text-on-surface">{title}</h2>
          {#if description}
            <p
              id={descriptionId}
              class="font-body text-body-sm text-on-surface-variant text-pretty"
            >
              {description}
            </p>
          {/if}
        </div>
        <button
          type="button"
          onclick={onClose}
          aria-label={closeLabel}
          class="-mr-sm -mt-sm inline-flex h-11 w-11 shrink-0 items-center justify-center rounded-full text-on-surface-variant transition-colors duration-state-change ease-state-change hover:bg-surface-container focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-primary"
        >
          <Icon name="close" />
        </button>
      </div>

      {@render children()}
    </div>
  </div>
{/if}
