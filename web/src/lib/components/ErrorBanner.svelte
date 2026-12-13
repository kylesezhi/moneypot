<script lang="ts">
  import Banner from './Banner.svelte';

  interface Props {
    message: string;
    title?: string;
    retryLabel?: string;
    onRetry?: () => void;
    class?: string;
  }

  let {
    message,
    title = 'Something went wrong',
    retryLabel = 'Try again',
    onRetry,
    class: className = '',
  }: Props = $props();
</script>

<Banner tone="error" {title} class={className}>
  <p>{message}</p>
  {#if onRetry}
    <button
      type="button"
      onclick={onRetry}
      class="mt-xs inline-flex min-h-11 items-center rounded-full bg-on-error-container/10 px-lg py-sm font-label text-label-lg transition-colors duration-state-change ease-state-change hover:bg-on-error-container/20 focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-on-error-container"
    >
      {retryLabel}
    </button>
  {/if}
</Banner>
