<script lang="ts">
  import { Tabs as TabsPrimitive } from 'bits-ui';
  import { cn } from '$lib/utils';

  export let value: string;
  export let className = '';
</script>

<TabsPrimitive.Content class={cn('tabs-content', className)} {value} {...$$restProps}>
  <slot />
</TabsPrimitive.Content>

<style>
  :global(.tabs-content) {
    min-width: 0;
    min-height: 0;
    overflow: hidden;
  }
</style>
