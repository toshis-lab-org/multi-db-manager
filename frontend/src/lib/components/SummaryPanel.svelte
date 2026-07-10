<script lang="ts">
  import { RefreshCw } from '@lucide/svelte';
  import { getDataSourceSummary, type DataSourceSummary } from '$lib/api/dataSources';
  import type { DataSourceFormValue } from '$lib/components/DataSourceForm.svelte';
  import Button from '$lib/components/ui/Button.svelte';
  import { t, translateBackendText } from '$lib/i18n';

  export let dataSource: DataSourceFormValue;

  let summary: DataSourceSummary | null = null;
  let isLoading = false;
  let error = '';
  let loadSequence = 0;

  $: if (dataSource?.id) {
    void loadSummary(dataSource.id);
  }

  async function loadSummary(dataSourceID: string) {
    const sequence = ++loadSequence;
    isLoading = true;
    error = '';

    try {
      const nextSummary = await getDataSourceSummary(dataSourceID);
      if (sequence !== loadSequence) {
        return;
      }
      summary = nextSummary;
    } catch (err) {
      if (sequence !== loadSequence) {
        return;
      }
      summary = null;
      error = err instanceof Error ? err.message : $t.summaryLoadFailed;
    } finally {
      if (sequence === loadSequence) {
        isLoading = false;
      }
    }
  }

  function visibleSections() {
    return summary?.sections.filter((section) => section.items.length > 0) ?? [];
  }

  function dataSourceEndpoint() {
    if (dataSource.driver === 'sqlite') {
      return dataSource.database || '-';
    }
    return `${dataSource.host}:${dataSource.port}`;
  }
</script>

<section class="summary-panel" aria-label={`${dataSource.name} summary`}>
  <header class="summary-header">
    <div>
      <h1>{dataSource.name}</h1>
      <p>{dataSource.driver} / {dataSourceEndpoint()}</p>
    </div>
    <div class="summary-actions">
      <span>{summary?.database || dataSource.database || '-'}</span>
      <Button
        aria-label={$t.summaryReload}
        disabled={isLoading}
        size="icon"
        type="button"
        variant="outline"
        on:click={() => void loadSummary(dataSource.id)}
      >
        <RefreshCw aria-hidden="true" size={15} />
      </Button>
    </div>
  </header>

  <div class="summary-body">
    <section class="summary-card pinned">
      <h2>{$t.connectionSettings}</h2>
      <div class="summary-card-content">
        <dl>
          {#if dataSource.driver === 'sqlite'}
            <div>
              <dt>File</dt>
              <dd>{dataSource.database || '-'}</dd>
            </div>
          {:else}
            <div>
              <dt>Host</dt>
              <dd>{dataSource.host}:{dataSource.port}</dd>
            </div>
          {/if}
          <div>
            <dt>Database</dt>
            <dd>{dataSource.database || '-'}</dd>
          </div>
          <div>
            <dt>User</dt>
            <dd>{dataSource.username || '-'}</dd>
          </div>
        </dl>
      </div>
    </section>

    {#if isLoading && !summary}
      <section class="summary-card status">{$t.loading}</section>
    {:else if error}
      <section class="summary-card status error">
        <h2>{$t.fetchError}</h2>
        <p>{error}</p>
      </section>
    {/if}

    {#if summary}
      <section class="summary-card pinned">
        <h2>{$t.fetchResult}</h2>
        <div class="summary-card-content">
          <dl>
            <div>
              <dt>{$t.kind}</dt>
              <dd>{summary.kind || '-'}</dd>
            </div>
            <div>
              <dt>{$t.currentUser}</dt>
              <dd>{summary.currentUser || '-'}</dd>
            </div>
            <div>
              <dt>{$t.serverTime}</dt>
              <dd>{summary.serverTime || '-'}</dd>
            </div>
          </dl>
        </div>
      </section>

      {#each visibleSections() as section}
        <section class="summary-card">
          <h2>{translateBackendText(section.title)}</h2>
          <div class="summary-card-content">
            <dl>
              {#each section.items as item}
                <div>
                  <dt>{translateBackendText(item.label)}</dt>
                  <dd title={item.description || item.value}>{item.value || '-'}</dd>
                </div>
              {/each}
            </dl>
          </div>
        </section>
      {/each}
    {/if}
  </div>
</section>

<style>
  .summary-panel {
    display: grid;
    grid-template-rows: auto minmax(0, 1fr);
    width: 100%;
    height: 100%;
    min-width: 0;
    min-height: 0;
    overflow: hidden;
    background: var(--background);
  }

  .summary-header {
    display: flex;
    align-items: center;
    justify-content: space-between;
    gap: 16px;
    border-bottom: 1px solid var(--border);
    padding: 14px 18px;
  }

  h1,
  h2,
  p,
  dl,
  dd {
    margin: 0;
  }

  h1 {
    font-size: 20px;
    line-height: 1.35;
  }

  h2 {
    font-size: 14px;
    line-height: 1.35;
  }

  .summary-header p {
    margin-top: 4px;
    color: var(--muted-foreground);
    font-size: 13px;
  }

  .summary-actions {
    display: inline-flex;
    align-items: center;
    max-width: 360px;
    gap: 8px;
  }

  .summary-actions span {
    max-width: 260px;
    overflow: hidden;
    border: 1px solid var(--border);
    border-radius: 999px;
    color: var(--muted-foreground);
    font-size: 12px;
    font-weight: 700;
    padding: 3px 8px;
    text-overflow: ellipsis;
    white-space: nowrap;
  }

  .summary-body {
    display: grid;
    grid-template-columns: repeat(auto-fill, 320px);
    align-content: start;
    justify-content: start;
    gap: 12px;
    min-height: 0;
    overflow: auto;
    padding: 18px;
  }

  .summary-card {
    display: grid;
    grid-template-rows: auto minmax(0, 1fr);
    min-width: 0;
    width: 320px;
    height: 240px;
    border: 1px solid var(--border);
    border-radius: var(--radius-md);
    background: var(--card);
    overflow: hidden;
  }

  .summary-card h2 {
    border-bottom: 1px solid var(--border);
    background: var(--border);
    padding: 10px 12px;
  }

  .summary-card-content {
    min-width: 0;
    min-height: 0;
    overflow: auto;
    padding: 12px;
  }

  .summary-card.status {
    display: flex;
    align-items: center;
    height: 240px;
    padding: 12px;
    color: var(--muted-foreground);
    font-size: 13px;
    line-height: 1.5;
  }

  .summary-card.status.error {
    color: var(--destructive);
  }

  dl {
    display: grid;
    gap: 10px;
  }

  dt {
    margin-bottom: 3px;
    color: var(--muted-foreground);
    font-size: 12px;
    font-weight: 700;
  }

  dd {
    overflow: hidden;
    color: var(--foreground);
    font-size: 13px;
    line-height: 1.4;
    text-overflow: ellipsis;
    white-space: nowrap;
  }

  :global(.button:disabled) {
    cursor: not-allowed;
    opacity: 0.45;
  }

  @media (max-width: 760px) {
    .summary-header {
      align-items: stretch;
      flex-direction: column;
    }

    .summary-actions {
      justify-content: space-between;
      max-width: none;
    }
  }
</style>
