<script lang="ts">
  import { ChevronLeft, ChevronRight, RefreshCw, Search } from '@lucide/svelte';
  import {
    getRedisKeyDetail,
    searchRedisKeys,
    type RedisKeyDetail,
    type RedisKeyRow,
    type RedisKeySearchMode,
    type RedisKeySearchResult
  } from '$lib/api/dataSources';
  import type { DataSourceFormValue } from '$lib/components/DataSourceForm.svelte';
  import Button from '$lib/components/ui/Button.svelte';
  import Input from '$lib/components/ui/Input.svelte';
  import Select from '$lib/components/ui/Select.svelte';
  import { formatMessage, t, translateBackendText } from '$lib/i18n';
  import { notify } from '$lib/stores/toasts';
  import Grid, {
    type GridCellSelection,
    type GridColumn,
    type GridRow
  } from '@toshis-lab/svelte-ui/Grid';

  export let dataSource: DataSourceFormValue;

  type PageSize = 100 | 500 | 1000;

  let mode: RedisKeySearchMode = 'prefix';
  let query = '';
  let pageSize: PageSize = 100;
  let timeoutMs = 3000;
  let pageIndex = 0;
  let pageCursors = ['0'];
  let result: RedisKeySearchResult | null = null;
  let selectedKey = '';
  let detail: RedisKeyDetail | null = null;
  let isSearching = false;
  let isLoadingDetail = false;
  let searchError = '';
  let detailError = '';

  const keyColumns: GridColumn[] = [
    { id: 'key', label: 'key', width: 360 },
    { id: 'type', label: 'type', width: 100 },
    { id: 'ttl', label: 'ttl', width: 100 },
    { id: 'memory', label: 'memory', width: 120 }
  ];

  $: keyRows = (result?.rows ?? []).map(toGridRow);
  $: selectedJSON = detail ? stringifyJSON(detail.value) : '';

  async function startSearch() {
    pageIndex = 0;
    pageCursors = ['0'];
    selectedKey = '';
    detail = null;
    await loadPage('0', 0);
  }

  async function refreshPage() {
    await loadPage(pageCursors[pageIndex] ?? '0', pageIndex);
  }

  async function nextPage() {
    if (!result?.canGoNext) {
      return;
    }
    const nextCursor = result.cursor || '0';
    pageCursors = [...pageCursors.slice(0, pageIndex + 1), nextCursor];
    await loadPage(nextCursor, pageIndex + 1);
  }

  async function previousPage() {
    if (pageIndex <= 0) {
      return;
    }
    const nextPageIndex = pageIndex - 1;
    await loadPage(pageCursors[nextPageIndex] ?? '0', nextPageIndex);
  }

  async function loadPage(cursor: string, nextPageIndex: number) {
    if (mode !== 'pattern' && query.trim() === '') {
      notify.warning($t.redisEnterSearchQuery);
      return;
    }

    isSearching = true;
    searchError = '';

    try {
      const nextResult = await searchRedisKeys(dataSource.id, {
        mode,
        query: query.trim(),
        cursor,
        pageSize,
        timeoutMs
      });
      result = nextResult;
      pageIndex = nextPageIndex;
      selectedKey = nextResult.rows[0]?.key ?? '';
      detail = null;
      detailError = '';
      showResultWarnings(nextResult);
      if (selectedKey) {
        await loadDetail(selectedKey);
      }
    } catch (err) {
      searchError = err instanceof Error ? err.message : $t.redisSearchFailed;
      notify.error(searchError);
    } finally {
      isSearching = false;
    }
  }

  async function loadDetail(key: string) {
    selectedKey = key;
    isLoadingDetail = true;
    detailError = '';

    try {
      const nextDetail = await getRedisKeyDetail(dataSource.id, key, timeoutMs);
      detail = nextDetail;
      for (const warning of nextDetail.warnings ?? []) {
        notify.warning(translateBackendText(warning));
      }
    } catch (err) {
      detail = null;
      detailError = err instanceof Error ? err.message : $t.redisDetailFailed;
      notify.error(detailError);
    } finally {
      isLoadingDetail = false;
    }
  }

  function showResultWarnings(nextResult: RedisKeySearchResult) {
    if (nextResult.timedOut) {
      notify.warning(formatMessage($t.redisTimedOut, { count: nextResult.rows.length }));
    }
    for (const warning of nextResult.warnings ?? []) {
      notify.warning(translateBackendText(warning));
    }
  }

  function handlePageSizeChange(event: Event) {
    const value = Number((event.currentTarget as HTMLSelectElement | null)?.value);
    if (value === 100 || value === 500 || value === 1000) {
      pageSize = value;
    }
  }

  function handleTimeoutChange(event: Event) {
    const value = Number((event.currentTarget as HTMLSelectElement | null)?.value);
    if (Number.isFinite(value) && value > 0) {
      timeoutMs = value;
    }
  }

  function handleQueryKeydown(event: Event) {
    const keyboardEvent = event as KeyboardEvent;
    if (keyboardEvent.key === 'Enter') {
      void startSearch();
    }
  }

  function handleCellSelect(selection: GridCellSelection) {
    void loadDetail(selection.rowID);
  }

  function handleRowSelect(row: GridRow) {
    void loadDetail(row.id);
  }

  function toGridRow(row: RedisKeyRow): GridRow {
    return {
      id: row.key,
      cells: {
        key: row.key,
        type: row.type,
        ttl: ttlLabel(row.ttlSeconds),
        memory: memoryLabel(row.memoryBytes)
      }
    };
  }

  function ttlLabel(seconds: number) {
    if (seconds === -1) {
      return 'no expire';
    }
    if (seconds === -2) {
      return 'missing';
    }
    return `${seconds}s`;
  }

  function memoryLabel(bytes: number) {
    if (!bytes) {
      return '-';
    }
    if (bytes < 1024) {
      return `${bytes} B`;
    }
    if (bytes < 1024 * 1024) {
      return `${(bytes / 1024).toFixed(1)} KB`;
    }
    return `${(bytes / 1024 / 1024).toFixed(1)} MB`;
  }

  function stringifyJSON(value: unknown) {
    if (typeof value === 'string') {
      return value;
    }
    try {
      return JSON.stringify(value, null, 2);
    } catch {
      return String(value);
    }
  }
</script>

<section class="redis-browser">
  <section class="key-list-pane" aria-label={$t.redisSearch}>
    <header class="redis-toolbar">
      <div class="search-row">
        <Select bind:value={mode} className="mode-select">
          <option value="exact">{$t.exactMatch}</option>
          <option value="prefix">{$t.prefixMatch}</option>
          <option value="contains">{$t.containsMatch}</option>
          <option value="suffix">{$t.suffixMatch}</option>
          <option value="pattern">pattern</option>
        </Select>
        <Input
          bind:value={query}
          autocomplete="off"
          placeholder={mode === 'pattern' ? 'session:*' : 'key'}
          on:keydown={handleQueryKeydown}
        />
        <Button disabled={isSearching} type="button" on:click={() => void startSearch()}>
          <Search aria-hidden="true" size={14} />
          {$t.search}
        </Button>
      </div>

      <div class="option-row">
        <label>
          <span>{$t.count}</span>
          <Select value={String(pageSize)} className="compact-select" on:change={handlePageSizeChange}>
            <option value="100">100</option>
            <option value="500">500</option>
            <option value="1000">1000</option>
          </Select>
        </label>
        <label>
          <span>timeout</span>
          <Select value={String(timeoutMs)} className="compact-select" on:change={handleTimeoutChange}>
            <option value="1000">{formatMessage($t.seconds, { count: 1 })}</option>
            <option value="3000">{formatMessage($t.seconds, { count: 3 })}</option>
            <option value="5000">{formatMessage($t.seconds, { count: 5 })}</option>
            <option value="10000">{formatMessage($t.seconds, { count: 10 })}</option>
            <option value="30000">{formatMessage($t.seconds, { count: 30 })}</option>
          </Select>
        </label>
        <Button
          aria-label={$t.reload}
          disabled={isSearching || !result}
          size="icon"
          type="button"
          variant="outline"
          on:click={() => void refreshPage()}
        >
          <RefreshCw aria-hidden="true" size={14} />
        </Button>
      </div>
    </header>

    <div class="key-list-body">
      {#if searchError}
        <div class="pane-status error">{searchError}</div>
      {:else if isSearching && !result}
        <div class="pane-status">{$t.searching}</div>
      {:else if result}
        <Grid
          columns={keyColumns}
          rows={keyRows}
          selectedRowID={selectedKey}
          onCellSelect={handleCellSelect}
          onRowSelect={handleRowSelect}
        />
      {:else}
        <div class="pane-placeholder">{$t.redisSearchHint}</div>
      {/if}
    </div>

    <footer class="key-list-footer">
      <Button
        aria-label={$t.previousPage}
        disabled={isSearching || pageIndex <= 0}
        size="icon"
        type="button"
        variant="outline"
        on:click={() => void previousPage()}
      >
        <ChevronLeft aria-hidden="true" size={15} />
      </Button>
      <span>{result ? `${pageIndex + 1} / ${formatMessage($t.itemsCount, { count: result.rows.length })}` : $t.unsearched}</span>
      <Button
        aria-label={$t.nextPage}
        disabled={isSearching || !result?.canGoNext}
        size="icon"
        type="button"
        variant="outline"
        on:click={() => void nextPage()}
      >
        <ChevronRight aria-hidden="true" size={15} />
      </Button>
    </footer>
  </section>

  <section class="key-detail-pane" aria-label={$t.redisKeyDetail}>
    {#if isLoadingDetail}
      <div class="pane-status">{$t.loadingDetail}</div>
    {:else if detailError}
      <div class="pane-status error">{detailError}</div>
    {:else if detail}
      <header class="detail-header">
        <div>
          <h2>{detail.key}</h2>
          <p>{detail.type} / TTL {ttlLabel(detail.ttlSeconds)} / {memoryLabel(detail.memoryBytes)}</p>
        </div>
      </header>
      <pre>{selectedJSON}</pre>
    {:else}
      <div class="pane-placeholder">{$t.selectKeyHint}</div>
    {/if}
  </section>
</section>

<style>
  .redis-browser {
    display: grid;
    grid-template-columns: minmax(360px, 48%) minmax(0, 1fr);
    width: 100%;
    height: 100%;
    min-width: 0;
    min-height: 0;
    overflow: hidden;
    background: var(--background);
  }

  .key-list-pane,
  .key-detail-pane {
    display: grid;
    min-width: 0;
    min-height: 0;
    overflow: hidden;
  }

  .key-list-pane {
    grid-template-rows: auto minmax(0, 1fr) auto;
    border-right: 1px solid var(--border);
  }

  .key-detail-pane {
    grid-template-rows: auto minmax(0, 1fr);
  }

  .redis-toolbar {
    display: grid;
    gap: 8px;
    border-bottom: 1px solid var(--border);
    padding: 10px;
  }

  .search-row,
  .option-row {
    display: flex;
    align-items: center;
    gap: 8px;
    min-width: 0;
  }

  .search-row {
    display: grid;
    grid-template-columns: 112px minmax(0, 1fr) auto;
  }

  .option-row label {
    display: inline-flex;
    align-items: center;
    gap: 6px;
    color: var(--muted-foreground);
    font-size: 12px;
    font-weight: 700;
  }

  :global(.mode-select) {
    height: 32px;
  }

  :global(.compact-select) {
    width: 96px;
    height: 30px;
    font-size: 13px;
  }

  .key-list-body {
    min-width: 0;
    min-height: 0;
    overflow: hidden;
  }

  .key-list-footer {
    display: flex;
    align-items: center;
    justify-content: flex-end;
    gap: 8px;
    border-top: 1px solid var(--border);
    padding: 8px 10px;
  }

  .key-list-footer span {
    min-width: 88px;
    color: var(--muted-foreground);
    font-size: 12px;
    font-weight: 700;
    text-align: center;
  }

  .detail-header {
    min-width: 0;
    border-bottom: 1px solid var(--border);
    padding: 12px;
  }

  .detail-header h2,
  .detail-header p {
    margin: 0;
  }

  .detail-header h2 {
    overflow: hidden;
    color: var(--foreground);
    font-size: 14px;
    line-height: 1.35;
    text-overflow: ellipsis;
    white-space: nowrap;
  }

  .detail-header p {
    margin-top: 4px;
    color: var(--muted-foreground);
    font-size: 12px;
  }

  pre {
    min-width: 0;
    min-height: 0;
    margin: 0;
    overflow: auto;
    background: var(--background);
    color: var(--foreground);
    font-family: ui-monospace, SFMono-Regular, Menlo, Monaco, Consolas, monospace;
    font-size: 12px;
    line-height: 1.55;
    padding: 12px;
    white-space: pre-wrap;
    word-break: break-word;
  }

  .pane-status,
  .pane-placeholder {
    padding: 12px;
    color: var(--muted-foreground);
    font-size: 13px;
    line-height: 1.45;
  }

  .pane-status.error {
    color: var(--destructive);
  }

  @media (max-width: 860px) {
    .redis-browser {
      grid-template-columns: 1fr;
      grid-template-rows: minmax(320px, 52%) minmax(0, 1fr);
    }

    .key-list-pane {
      border-right: 0;
      border-bottom: 1px solid var(--border);
    }
  }
</style>
