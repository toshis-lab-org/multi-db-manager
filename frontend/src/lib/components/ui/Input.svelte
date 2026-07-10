<script lang="ts">
  import { cn } from '$lib/utils';

  export let className = '';
  export let value = '';
</script>

<input class={cn('input', className)} bind:value {...$$restProps} />

<style>
  .input {
    width: 100%;
    height: 34px;
    min-width: 0;
    border: 1px solid var(--border);
    border-radius: var(--radius-sm);
    background: var(--background);
    color: var(--foreground);
    font: inherit;
    font-size: 14px;
    outline: none;
    padding: 0 10px;
  }

  .input:focus {
    border-color: var(--ring);
    box-shadow: 0 0 0 3px var(--ring-soft);
  }
</style>
