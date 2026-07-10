<script lang="ts">
  import { Tabs as TabsPrimitive } from 'bits-ui';
  import { cn } from '$lib/utils';

  export let value: string | undefined = undefined;
  export let onValueChange: (value: string) => void = () => {};
  export let activationMode: 'manual' | 'automatic' = 'manual';
  export let className = '';
</script>

<TabsPrimitive.Root
  class={cn('tabs', className)}
  {value}
  {onValueChange}
  {activationMode}
  {...$$restProps}
>
  <slot />
</TabsPrimitive.Root>

<style>
  :global(.tabs) {
    display: grid;
    grid-template-rows: auto minmax(0, 1fr);
    width: 100%;
    height: 100%;
    min-width: 0;
    min-height: 0;
    overflow: hidden;
  }
</style>
