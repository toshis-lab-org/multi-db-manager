<script lang="ts">
  import { Tabs as TabsPrimitive } from 'bits-ui';
  import { cn } from '$lib/utils';

  export let value: string;
  export let className = '';
</script>

<TabsPrimitive.Trigger class={cn('tabs-trigger', className)} {value} {...$$restProps}>
  <slot />
</TabsPrimitive.Trigger>

<style>
  :global(.tabs-trigger) {
    display: inline-flex;
    align-items: center;
    flex: 1 1 auto;
    min-width: 0;
    height: 36px;
    border: 0;
    background: transparent;
    color: var(--muted-foreground);
    cursor: pointer;
    font: inherit;
    font-size: 13px;
    padding: 0 6px 0 12px;
  }

  :global(.tabs-trigger[data-state='active']) {
    color: var(--foreground);
  }
</style>
