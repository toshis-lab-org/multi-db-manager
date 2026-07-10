<script lang="ts">
  import { Tabs as TabsPrimitive } from 'bits-ui';
  import { cn } from '$lib/utils';

  export let className = '';
</script>

<TabsPrimitive.List class={cn('tabs-list', className)} {...$$restProps}>
  <slot />
</TabsPrimitive.List>

<style>
  :global(.tabs-list) {
    display: flex;
    min-width: 0;
    height: 37px;
    overflow: hidden;
    border-bottom: 1px solid var(--border);
    background: var(--card);
  }
</style>
