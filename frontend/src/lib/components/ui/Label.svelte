<script lang="ts">
  import { cn } from '$lib/utils';

  export let className = '';
</script>

<label class={cn('label', className)} {...$$restProps}>
  <slot />
</label>

<style>
  .label {
    display: grid;
    gap: 6px;
    min-width: 0;
  }

  .label :global(span) {
    color: var(--muted-foreground);
    font-size: 12px;
    font-weight: 700;
  }
</style>
