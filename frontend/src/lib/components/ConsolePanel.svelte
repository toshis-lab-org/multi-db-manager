<script lang="ts">
  import { Play, Save } from '@lucide/svelte';
  import { browser } from '$app/environment';
  import { onDestroy, onMount } from 'svelte';
  import {
    executeDataSourceQuery,
    listSavedQueries,
    saveQuery,
    type QueryResult,
    type SavedQuery
  } from '$lib/api/dataSources';
  import SqlEditor from '$lib/components/SqlEditor.svelte';
  import Button from '$lib/components/ui/Button.svelte';
  import {
    Tabs,
    TabsContent,
    TabsList,
    TabsTrigger
  } from '$lib/components/ui/tabs';
  import type { SQLNamespace } from '@codemirror/lang-sql';
  import type { DataSourceFormValue } from '$lib/components/DataSourceForm.svelte';
  import Grid, { type GridRow } from '@toshis-lab/svelte-ui/Grid';
  import { saveDataSourceTabQuery } from '$lib/stores/dataSourceTabs';
  import { formatMessage, locale, t } from '$lib/i18n';

  type QueryHistory = {
    id: string;
    sql: string;
    executedAt: string;
  };

  type ResultTab = {
    id: string;
    title: string;
    sql: string;
    executedAt: string;
    status: 'running' | 'success' | 'error';
    message: string;
    result: QueryResult | null;
  };

  export let dataSource: DataSourceFormValue;
  export let tabID: string;
  export let initialQueryText = '';

  let panelElement: HTMLElement;
  let topPanePercent = 52;
  let isResizing = false;
  let sqlText = initialQueryText || defaultQueryText(dataSource.driver);
  let savedQueries: SavedQuery[] = [];
  let queryHistory: QueryHistory[] = [];
  let resultTabs: ResultTab[] = [];
  let activeResultTabID: string | undefined;
  let selectedSavedQueryID = '';
  let selectedHistoryID = '';
  let savedQueryError = '';
  let initializedTabID = '';
  let sqlEditor: SqlEditor;

  const minPaneHeight = 120;
  const schema: SQLNamespace = {
    information_schema: {
      tables: ['table_schema', 'table_name', 'table_type'],
      columns: ['table_schema', 'table_name', 'column_name', 'data_type', 'is_nullable']
    }
  };

  $: storagePrefix = `multi-db-manager.console.${tabID}`;
  $: if (tabID !== initializedTabID) {
    initializedTabID = tabID;
    sqlText = initialQueryText || defaultQueryText(dataSource.driver);
  }

  function startResize(event: PointerEvent) {
    event.preventDefault();
    isResizing = true;
    updatePaneSize(event.clientY);
    window.addEventListener('pointermove', resize);
    window.addEventListener('pointerup', stopResize);
  }

  function resize(event: PointerEvent) {
    updatePaneSize(event.clientY);
  }

  function stopResize() {
    isResizing = false;
    window.removeEventListener('pointermove', resize);
    window.removeEventListener('pointerup', stopResize);
  }

  function updatePaneSize(clientY: number) {
    if (!panelElement) {
      return;
    }

    const rect = panelElement.getBoundingClientRect();
    const minPercent = (minPaneHeight / rect.height) * 100;
    const maxPercent = 100 - minPercent;
    const nextPercent = ((clientY - rect.top) / rect.height) * 100;
    topPanePercent = Math.min(maxPercent, Math.max(minPercent, nextPercent));
  }

  function resizeWithKeyboard(event: KeyboardEvent) {
    if (event.key !== 'ArrowUp' && event.key !== 'ArrowDown') {
      return;
    }

    event.preventDefault();
    const delta = event.key === 'ArrowUp' ? -4 : 4;
    topPanePercent = Math.min(85, Math.max(15, topPanePercent + delta));
  }

  async function executeQuery(sql: string) {
    const queries = dataSource.driver === 'mongodb' ? [sql.trim()].filter(Boolean) : splitSqlStatements(sql);
    if (queries.length === 0) {
      return;
    }
    await persistCurrentQueryText();

    for (const query of queries) {
      await executeSingleQuery(query);
    }
  }

  async function executeSingleQuery(query: string) {
    const now = new Date().toISOString();
    const id = crypto.randomUUID();
    queryHistory = [{ id, sql: query, executedAt: now }, ...queryHistory].slice(0, 50);
    persistJSON(`${storagePrefix}.history`, queryHistory);

    const result: ResultTab = {
      id,
      title: `Result ${resultTabs.length + 1}`,
      sql: query,
      executedAt: now,
      status: 'running',
      message: $t.running,
      result: null
    };
    resultTabs = [...resultTabs, result];
    activeResultTabID = id;

    try {
      const queryResult = await executeDataSourceQuery(dataSource.id, query);
      resultTabs = resultTabs.map((tab) =>
        tab.id === id
          ? {
              ...tab,
              status: 'success',
              message: resultMessage(queryResult),
              result: queryResult
            }
          : tab
      );
    } catch (err) {
      resultTabs = resultTabs.map((tab) =>
        tab.id === id
          ? {
              ...tab,
              status: 'error',
              message: err instanceof Error ? err.message : $t.queryExecuteFailed,
              result: null
            }
          : tab
      );
    }
  }

  function splitSqlStatements(sql: string) {
    const statements: string[] = [];
    let current = '';
    let quote: "'" | '"' | '`' | '' = '';
    let isLineComment = false;
    let isBlockComment = false;

    for (let index = 0; index < sql.length; index += 1) {
      const char = sql[index];
      const nextChar = sql[index + 1] ?? '';
      current += char;

      if (isLineComment) {
        if (char === '\n') {
          isLineComment = false;
        }
        continue;
      }

      if (isBlockComment) {
        if (char === '*' && nextChar === '/') {
          current += nextChar;
          index += 1;
          isBlockComment = false;
        }
        continue;
      }

      if (quote) {
        if (char === '\\' && (quote === "'" || quote === '"') && nextChar) {
          current += nextChar;
          index += 1;
          continue;
        }
        if (char === quote) {
          if (nextChar === quote && quote !== '`') {
            current += nextChar;
            index += 1;
            continue;
          }
          quote = '';
        }
        continue;
      }

      if (char === '-' && nextChar === '-') {
        isLineComment = true;
        current += nextChar;
        index += 1;
        continue;
      }

      if (char === '#') {
        isLineComment = true;
        continue;
      }

      if (char === '/' && nextChar === '*') {
        isBlockComment = true;
        current += nextChar;
        index += 1;
        continue;
      }

      if (char === "'" || char === '"' || char === '`') {
        quote = char;
        continue;
      }

      if (char === ';') {
        const statement = current.trim();
        if (statement) {
          statements.push(statement);
        }
        current = '';
      }
    }

    const lastStatement = current.trim();
    if (lastStatement) {
      statements.push(lastStatement);
    }
    return statements;
  }

  async function saveCurrentQuery() {
    const query = sqlText.trim();
    if (!query) {
      return;
    }

    try {
      savedQueryError = '';
      const savedQuery = await saveQuery(dataSource.id, firstQueryLine(query), query);
      savedQueries = [savedQuery, ...savedQueries];
      selectedSavedQueryID = savedQuery.id;
    } catch (err) {
      savedQueryError = err instanceof Error ? err.message : $t.querySaveFailed;
    }
  }

  function applySavedQuery() {
    const savedQuery = savedQueries.find((item) => item.id === selectedSavedQueryID);
    if (savedQuery) {
      sqlText = savedQuery.sql;
      void persistCurrentQueryText();
    }
  }

  function applyHistory() {
    const history = queryHistory.find((item) => item.id === selectedHistoryID);
    if (history) {
      sqlText = history.sql;
      void persistCurrentQueryText();
    }
  }

  function closeResultTab(id: string) {
    const nextTabs = resultTabs.filter((tab) => tab.id !== id);
    resultTabs = nextTabs;
    if (activeResultTabID === id) {
      activeResultTabID = nextTabs.at(-1)?.id;
    }
  }

  function firstQueryLine(query: string) {
    return query.split('\n').find((line) => line.trim())?.trim().slice(0, 80) ?? 'Untitled query';
  }

  function formatDateTime(value: string) {
    return new Intl.DateTimeFormat($locale === 'ja' ? 'ja-JP' : 'en-US', {
      month: '2-digit',
      day: '2-digit',
      hour: '2-digit',
      minute: '2-digit',
      second: '2-digit'
    }).format(new Date(value));
  }

  function resultMessage(result: QueryResult) {
    if (result.columns.length > 0) {
      return formatMessage($t.rowsResult, { count: result.rows.length, duration: result.durationMs });
    }
    return formatMessage($t.rowsAffected, { count: result.affectedRows, duration: result.durationMs });
  }

  function queryGridRows(rows: Record<string, unknown>[]): GridRow[] {
    return rows.map((row, index) => ({
      id: `query-row:${index}`,
      cells: row
    }));
  }

  function defaultQueryText(driver: string) {
    if (driver === 'mongodb') {
      return JSON.stringify(
        {
          collection: 'collection_name',
          operation: 'find',
          filter: {},
          sort: { _id: 1 },
          limit: 100
        },
        null,
        2
      );
    }
    return 'SELECT *\nFROM ';
  }

  function persistJSON(key: string, value: unknown) {
    if (browser) {
      localStorage.setItem(key, JSON.stringify(value));
    }
  }

  function readJSON<T>(key: string, fallbackValue: T): T {
    if (!browser) {
      return fallbackValue;
    }

    try {
      const rawValue = localStorage.getItem(key);
      return rawValue ? (JSON.parse(rawValue) as T) : fallbackValue;
    } catch {
      return fallbackValue;
    }
  }

  onMount(() => {
    queryHistory = readJSON<QueryHistory[]>(`${storagePrefix}.history`, []);
    void loadSavedQueries();
  });

  async function persistCurrentQueryText() {
    await saveDataSourceTabQuery(tabID, sqlText);
  }

  async function loadSavedQueries() {
    try {
      savedQueryError = '';
      savedQueries = await listSavedQueries(dataSource.id);
    } catch (err) {
      savedQueryError = err instanceof Error ? err.message : $t.savedQueryLoadFailed;
    }
  }

  onDestroy(stopResize);
</script>

  <section
    bind:this={panelElement}
    class:resizing={isResizing}
    class="console-panel"
    style={`--top-pane-percent: ${topPanePercent}%`}
  >
  <section class="console-pane query-pane" aria-label={$t.queryEditor}>
    <div class="pane-header query-header">
      <h2>{$t.query}</h2>
      <div class="query-actions">
        <select bind:value={selectedSavedQueryID} aria-label={$t.savedQueries} on:change={applySavedQuery}>
          <option value="">{$t.savedQueries}</option>
          {#each savedQueries as savedQuery}
            <option value={savedQuery.id}>{savedQuery.name}</option>
          {/each}
        </select>
        <select bind:value={selectedHistoryID} aria-label={$t.queryHistory} on:change={applyHistory}>
          <option value="">{$t.queryHistory}</option>
          {#each queryHistory as history}
            <option value={history.id}>{formatDateTime(history.executedAt)} {firstQueryLine(history.sql)}</option>
          {/each}
        </select>
        <Button
          aria-label={$t.saveCurrentQuery}
          size="icon"
          title={$t.saveCurrentQuery}
          type="button"
          variant="outline"
          on:click={saveCurrentQuery}
        >
          <Save aria-hidden="true" size={15} />
        </Button>
        <Button type="button" on:click={() => sqlEditor?.executeCurrentQuery()}>
          <Play aria-hidden="true" size={15} />
          {$t.execute}
        </Button>
      </div>
    </div>
    {#if savedQueryError}
      <p class="query-error">{savedQueryError}</p>
    {/if}
    <div class="editor-body">
      <SqlEditor
        bind:this={sqlEditor}
        bind:value={sqlText}
        driver={dataSource.driver}
        {schema}
        onBlur={persistCurrentQueryText}
        onExecute={executeQuery}
      />
    </div>
  </section>

  <div
    aria-label={$t.consoleResize}
    aria-orientation="vertical"
    aria-valuemax="100"
    aria-valuemin="0"
    aria-valuenow={Math.round(topPanePercent)}
    class="resize-handle"
    role="slider"
    tabindex="0"
    on:keydown={resizeWithKeyboard}
    on:pointerdown={startResize}
  ></div>

  <section class="console-pane result-pane" aria-label={$t.queryResult}>
    {#if resultTabs.length === 0}
      <div class="pane-header">
        <h2>{$t.results}</h2>
      </div>
      <div class="pane-body muted">{$t.resultPlaceholder}</div>
    {:else}
      <Tabs
        value={activeResultTabID}
        onValueChange={(value) => (activeResultTabID = value)}
        className="result-tabs"
      >
        <TabsList aria-label="Query result tabs">
          {#each resultTabs as resultTab}
            <div class="result-tab">
              <TabsTrigger value={resultTab.id}>{resultTab.title}</TabsTrigger>
              <button
                aria-label={formatMessage($t.closeTab, { name: resultTab.title })}
                class="result-close"
                type="button"
                on:click={() => closeResultTab(resultTab.id)}
              >
                ×
              </button>
            </div>
          {/each}
        </TabsList>

        {#each resultTabs as resultTab}
          <TabsContent value={resultTab.id}>
            <section class="result-content">
              <header>
                <div>
                  <strong class:error={resultTab.status === 'error'}>{resultTab.status}</strong>
                  <span>{formatDateTime(resultTab.executedAt)}</span>
                </div>
                <p>{resultTab.message}</p>
              </header>
              {#if resultTab.status === 'success' && resultTab.result}
                <Grid
                  columns={resultTab.result.columns.map((column) => ({
                    id: column.name,
                    label: column.name,
                    type: column.databaseType
                  }))}
                  rows={queryGridRows(resultTab.result.rows)}
                />
              {:else}
                <pre>{resultTab.sql}</pre>
              {/if}
            </section>
          </TabsContent>
        {/each}
      </Tabs>
    {/if}
  </section>
  </section>

<style>
  .console-panel {
    display: grid;
    grid-template-rows: minmax(120px, var(--top-pane-percent)) 8px minmax(120px, 1fr);
    width: 100%;
    height: 100%;
    min-width: 0;
    min-height: 0;
    overflow: hidden;
    background: var(--background);
  }

  .console-pane {
    display: grid;
    grid-template-rows: auto minmax(0, 1fr);
    min-width: 0;
    min-height: 0;
    overflow: hidden;
  }

  .query-pane {
    grid-template-rows: auto auto minmax(0, 1fr);
  }

  .pane-header {
    display: flex;
    align-items: center;
    justify-content: space-between;
    gap: 12px;
    min-height: 36px;
    border-bottom: 1px solid var(--border);
    background: var(--card);
    padding: 0 12px;
  }

  .query-actions {
    display: flex;
    align-items: center;
    min-width: 0;
    gap: 8px;
  }

  .query-error {
    margin: 0;
    border-bottom: 1px solid var(--border);
    background: var(--muted);
    color: #b42318;
    font-size: 12px;
    padding: 6px 12px;
  }

  select {
    max-width: 180px;
    min-width: 112px;
    height: 30px;
    border: 1px solid var(--border);
    border-radius: var(--radius-sm);
    background: var(--background);
    color: var(--foreground);
    font: inherit;
    font-size: 12px;
    padding: 0 8px;
  }

  .editor-body {
    min-width: 0;
    min-height: 0;
    overflow: hidden;
  }

  h2 {
    margin: 0;
    color: var(--foreground);
    font-size: 13px;
    line-height: 1.35;
  }

  .pane-body {
    min-width: 0;
    min-height: 0;
    overflow: hidden;
    padding: 12px;
    font-size: 13px;
  }

  .muted {
    color: var(--muted-foreground);
  }

  .result-tab {
    display: flex;
    align-items: center;
    min-width: 0;
  }

  .result-close {
    width: 24px;
    height: 36px;
    border: 0;
    background: transparent;
    color: var(--muted-foreground);
    cursor: pointer;
    font: inherit;
    padding: 0;
  }

  .result-close:hover {
    background: var(--accent);
    color: var(--foreground);
  }

  .result-content {
    display: flex;
    flex-direction: column;
    width: 100%;
    height: 100%;
    min-width: 0;
    min-height: 0;
    overflow: hidden;
    background: var(--background);
  }

  .result-content header {
    flex: 0 0 50px;
    display: grid;
    gap: 6px;
    min-height: 50px;
    border-bottom: 1px solid var(--border);
    padding: 8px 12px;
  }

  .result-content header div {
    display: flex;
    align-items: center;
    gap: 8px;
  }

  .result-content strong {
    font-size: 13px;
  }

  .result-content span,
  .result-content p {
    margin: 0;
    color: var(--muted-foreground);
    font-size: 12px;
  }

  .result-content :global(.result-grid) {
    flex: 1 1 auto;
  }

  :global(.result-pane > .result-tabs) {
    grid-row: 1 / -1;
  }

  :global(.result-tabs .tabs-content) {
    height: 100%;
    min-height: 0;
  }

  pre {
    min-width: 0;
    min-height: 0;
    overflow: auto;
    margin: 0;
    padding: 12px;
    color: var(--foreground);
    font-family:
      ui-monospace, SFMono-Regular, Menlo, Monaco, Consolas, "Liberation Mono", monospace;
    font-size: 12px;
    line-height: 1.5;
    white-space: pre-wrap;
  }

  .resize-handle {
    position: relative;
    width: 100%;
    height: 8px;
    border: 0;
    border-top: 1px solid var(--border);
    border-bottom: 1px solid var(--border);
    background: var(--muted);
    cursor: row-resize;
    padding: 0;
  }

  .resize-handle::before {
    position: absolute;
    top: 3px;
    left: 50%;
    width: 42px;
    height: 2px;
    border-radius: 999px;
    background: var(--border);
    content: "";
    transform: translateX(-50%);
  }

  .resize-handle:hover,
  .resize-handle:focus-visible,
  .resizing .resize-handle {
    background: var(--accent);
    outline: none;
  }

  .resize-handle:hover::before,
  .resize-handle:focus-visible::before,
  .resizing .resize-handle::before {
    background: var(--ring);
  }
</style>
