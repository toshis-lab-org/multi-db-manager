<script lang="ts">
  import { cn } from '$lib/utils';

  export let className = '';
  export let value = '';
</script>

<select class={cn('select', className)} bind:value {...$$restProps} on:change>
  <slot />
</select>

<style>
  .select {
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

  .select:focus {
    border-color: var(--ring);
    box-shadow: 0 0 0 3px var(--ring-soft);
  }
</style>
