<script lang="ts">
  import { cn } from '$lib/utils';

  export let variant: 'default' | 'ghost' | 'outline' = 'default';
  export let size: 'default' | 'icon' = 'default';
  export let type: 'button' | 'submit' | 'reset' = 'button';
  export let className = '';
</script>

<button
  class={cn('button', `button-${variant}`, `button-${size}`, className)}
  {type}
  {...$$restProps}
  on:click
>
  <slot />
</button>

<style>
  .button {
    display: inline-flex;
    align-items: center;
    justify-content: center;
    gap: 8px;
    border: 1px solid transparent;
    border-radius: var(--radius-sm);
    cursor: pointer;
    font: inherit;
    font-size: 13px;
    font-weight: 600;
    transition:
      background 120ms ease,
      border-color 120ms ease,
      color 120ms ease;
  }

  .button-default {
    border-color: var(--primary);
    background: var(--primary);
    color: var(--primary-foreground);
  }

  .button-outline {
    border-color: var(--border);
    background: var(--background);
    color: var(--foreground);
  }

  .button-ghost {
    background: transparent;
    color: var(--muted-foreground);
  }

  .button-default:hover {
    background: var(--primary-hover);
  }

  .button-outline:hover,
  .button-ghost:hover {
    background: var(--accent);
    color: var(--accent-foreground);
  }

  .button-default {
    height: 34px;
    padding: 0 14px;
  }

  .button-icon {
    width: 32px;
    height: 32px;
    padding: 0;
  }
</style>
