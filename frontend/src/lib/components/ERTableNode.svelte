<script lang="ts" context="module">
  export type ERTableNodeColumn = {
    name: string;
    databaseType: string;
    isPrimary: boolean;
    isForeign: boolean;
  };

  export type ERTableNodeData = {
    title: string;
    namespace: string;
    columns: ERTableNodeColumn[];
  };
</script>

<script lang="ts">
  import { Handle, Position } from '@xyflow/svelte';

  export let data: ERTableNodeData;
</script>

<div class="er-table-node">
  <Handle type="target" position={Position.Left} />
  <header>
    <span>{data.title}</span>
    {#if data.namespace}
      <small>{data.namespace}</small>
    {/if}
  </header>
  <div class="columns">
    {#each data.columns as column}
      <div class="column" class:primary={column.isPrimary} class:foreign={column.isForeign}>
        <span class="markers">
          {#if column.isPrimary}
            <abbr title="Primary key">PK</abbr>
          {/if}
          {#if column.isForeign}
            <abbr title="Foreign key">FK</abbr>
          {/if}
        </span>
        <span class="name">{column.name}</span>
        <span class="type">{column.databaseType || '-'}</span>
      </div>
    {/each}
  </div>
  <Handle type="source" position={Position.Right} />
</div>

<style>
  .er-table-node {
    width: 280px;
    overflow: hidden;
    border: 1px solid var(--border);
    border-radius: var(--radius-sm);
    background: var(--background);
    box-shadow: 0 10px 28px rgb(15 23 42 / 12%);
    color: var(--foreground);
  }

  header {
    display: flex;
    min-height: 38px;
    align-items: center;
    justify-content: space-between;
    gap: 10px;
    border-bottom: 1px solid var(--border);
    background: var(--muted);
    padding: 8px 10px;
  }

  header span {
    min-width: 0;
    overflow: hidden;
    font-size: 13px;
    font-weight: 700;
    text-overflow: ellipsis;
    white-space: nowrap;
  }

  header small {
    min-width: 0;
    overflow: hidden;
    color: var(--muted-foreground);
    font-size: 11px;
    text-overflow: ellipsis;
    white-space: nowrap;
  }

  .columns {
    max-height: 260px;
    overflow: auto;
  }

  .column {
    display: grid;
    grid-template-columns: 42px minmax(0, 1fr) minmax(72px, 0.72fr);
    gap: 8px;
    align-items: center;
    border-bottom: 1px solid color-mix(in srgb, var(--border) 64%, transparent);
    padding: 6px 10px;
    font-size: 12px;
  }

  .column:last-child {
    border-bottom: 0;
  }

  .column.primary {
    background: color-mix(in srgb, var(--primary) 8%, transparent);
  }

  .column.foreign:not(.primary) {
    background: color-mix(in srgb, var(--accent) 56%, transparent);
  }

  .markers {
    display: inline-flex;
    gap: 3px;
  }

  abbr {
    border: 0;
    border-radius: 3px;
    background: var(--foreground);
    color: var(--background);
    font-size: 9px;
    font-weight: 700;
    line-height: 1;
    padding: 3px 4px;
    text-decoration: none;
  }

  .name,
  .type {
    min-width: 0;
    overflow: hidden;
    text-overflow: ellipsis;
    white-space: nowrap;
  }

  .name {
    font-weight: 600;
  }

  .type {
    color: var(--muted-foreground);
    text-align: right;
  }

  :global(.svelte-flow__handle) {
    width: 8px;
    height: 8px;
    border: 1px solid var(--background);
    background: var(--primary);
  }
</style>
