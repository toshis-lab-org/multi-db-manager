<script lang="ts">
  import { ChevronLeft, ChevronRight, Eye, RefreshCw, Table2, X } from '@lucide/svelte';
  import { onDestroy } from 'svelte';
  import {
    getObjectDataResult,
    listDataObjects,
    type DataObject,
    type ObjectDataResult
  } from '$lib/api/dataSources';
  import type { DataSourceFormValue } from '$lib/components/DataSourceForm.svelte';
  import DocumentDataViewer from '$lib/components/DocumentDataViewer.svelte';
  import RedisKeyBrowser from '$lib/components/RedisKeyBrowser.svelte';
  import Button from '$lib/components/ui/Button.svelte';
  import Select from '$lib/components/ui/Select.svelte';
  import Grid, { type GridRow } from '@toshis-lab/svelte-ui/Grid';
  import {
    Tabs,
    TabsContent,
    TabsList,
    TabsTrigger
  } from '$lib/components/ui/tabs';
  import { formatMessage, t } from '$lib/i18n';

  export let dataSource: DataSourceFormValue;

  let panelElement: HTMLElement;
  let leftPanePercent = 28;
  let isResizing = false;
  let objects: DataObject[] = [];
  let selectedObject: DataObject | null = null;
  let objectTabs: ObjectTab[] = [];
  let activeObjectTabID = '';
  let isLoadingObjects = false;
  let objectLoadError = '';
  let loadSequence = 0;

  const minPaneWidth = 180;
  const pageSizeOptions = [25, 50, 100, 200, 500];

  type SortDirection = 'asc' | 'desc' | '';
  type ObjectTab = {
    id: string;
    object: DataObject;
    pageSize: number;
    offset: number;
    pageIndex: number;
    sortColumn: string;
    sortDirection: SortDirection;
    previousCursor: string;
    nextCursor: string;
    data: ObjectDataResult | null;
    isLoading: boolean;
    error: string;
  };

  $: tables = objects.filter((item) => objectKind(item) === 'table');
  $: views = objects.filter((item) => objectKind(item) === 'view');
  $: collections = objects.filter((item) => objectKind(item) === 'collection');
  $: if (dataSource?.id) {
    void loadObjects(dataSource.id);
  }

  async function loadObjects(dataSourceID: string) {
    const sequence = ++loadSequence;
    isLoadingObjects = true;
    objectLoadError = '';
    selectedObject = null;

    try {
      const items = await listDataObjects(dataSourceID);
      if (sequence !== loadSequence) {
        return;
      }
      objects = items;
      selectedObject = items[0] ?? null;
    } catch (err) {
      if (sequence !== loadSequence) {
        return;
      }
      objects = [];
      objectLoadError = err instanceof Error ? err.message : $t.objectLoadFailed;
    } finally {
      if (sequence === loadSequence) {
        isLoadingObjects = false;
      }
    }
  }

  function selectObject(item: DataObject) {
    selectedObject = item;
  }

  async function openObjectTab(item: DataObject) {
    selectObject(item);
    const id = objectTabID(item);
    const existing = objectTabs.find((tab) => tab.id === id);
    if (existing) {
      activeObjectTabID = existing.id;
      return;
    }

    const tab: ObjectTab = {
      id,
      object: item,
      pageSize: 500,
      offset: 0,
      pageIndex: 0,
      sortColumn: '',
      sortDirection: '',
      previousCursor: '',
      nextCursor: '',
      data: null,
      isLoading: false,
      error: ''
    };
    objectTabs = [...objectTabs, tab];
    activeObjectTabID = id;
    await loadObjectTabPage(id, {});
  }

  async function loadObjectTabPage(
    tabID: string,
    options: {
      pageSize?: number;
      offset?: number;
      sortColumn?: string;
      sortDirection?: SortDirection;
      cursor?: string;
      direction?: 'next' | 'previous' | '';
      pageIndex?: number;
    }
  ) {
    const tab = objectTabs.find((item) => item.id === tabID);
    if (!tab) {
      return;
    }

    const nextPageSize = options.pageSize ?? tab.pageSize;
    const nextOffset = options.offset ?? tab.offset;
    const nextSortColumn = options.sortColumn ?? tab.sortColumn;
    const nextSortDirection = options.sortDirection ?? tab.sortDirection;
    const nextPageIndex = options.pageIndex ?? tab.pageIndex;
    updateObjectTab(tabID, {
      pageSize: nextPageSize,
      offset: nextOffset,
      pageIndex: nextPageIndex,
      sortColumn: nextSortColumn,
      sortDirection: nextSortDirection,
      isLoading: true,
      error: ''
    });

    try {
      const data = await getObjectDataResult(dataSource.id, {
        ...tab.object,
        pageSize: nextPageSize,
        offset: nextOffset,
        sortColumn: nextSortColumn,
        sortDirection: nextSortDirection,
        cursor: options.cursor ?? '',
        direction: options.direction ?? ''
      });
      updateObjectTab(tabID, {
        data,
        pageSize: data.pageSize,
        offset: data.offset,
        pageIndex: nextPageIndex,
        sortColumn: data.sortColumn,
        sortDirection: data.sortDirection,
        previousCursor: data.previousCursor,
        nextCursor: data.nextCursor,
        isLoading: false,
        error: ''
      });
    } catch (err) {
      updateObjectTab(tabID, {
        isLoading: false,
        error: err instanceof Error ? err.message : $t.dataLoadFailed
      });
    }
  }

  function updateObjectTab(tabID: string, patch: Partial<ObjectTab>) {
    objectTabs = objectTabs.map((tab) => (tab.id === tabID ? { ...tab, ...patch } : tab));
  }

  function closeObjectTab(tabID: string) {
    const index = objectTabs.findIndex((tab) => tab.id === tabID);
    objectTabs = objectTabs.filter((tab) => tab.id !== tabID);
    if (activeObjectTabID === tabID) {
      activeObjectTabID = objectTabs[Math.max(0, index - 1)]?.id ?? objectTabs[0]?.id ?? '';
    }
  }

  function objectTabID(item: DataObject) {
    return `${objectKind(item)}:${objectNamespace(item)}:${item.name}`;
  }

  function objectKind(item: DataObject | null | undefined) {
    return item?.kind || item?.type || '';
  }

  function objectNamespace(item: DataObject | null | undefined) {
    return item?.namespace || item?.schema || '';
  }

  function objectLabel(item: DataObject | null | undefined) {
    return item?.displayName || item?.name || '';
  }

  function objectTypeLabel(item: DataObject) {
    const kind = objectKind(item);
    if (kind === 'table') {
      return $t.table;
    }
    if (kind === 'view') {
      return $t.view;
    }
    if (kind === 'collection') {
      return $t.collection;
    }
    return kind;
  }

  function changePageSize(tab: ObjectTab, value: string) {
    const pageSize = Number(value);
    if (!Number.isFinite(pageSize) || pageSize <= 0) {
      return;
    }
    void loadObjectTabPage(tab.id, {
      pageSize,
      offset: 0,
      cursor: '',
      direction: '',
      pageIndex: 0
    });
  }

  function handlePageSizeChange(tab: ObjectTab, event: Event) {
    const select = event.currentTarget as HTMLSelectElement | null;
    if (!select) {
      return;
    }
    changePageSize(tab, select.value);
  }

  function goToNextPage(tab: ObjectTab) {
    if (tab.data?.pagingStrategy === 'cursor') {
      void loadObjectTabPage(tab.id, {
        cursor: tab.nextCursor,
        direction: 'next',
        pageIndex: tab.pageIndex + 1
      });
      return;
    }
    void loadObjectTabPage(tab.id, {
      offset: tab.offset + tab.pageSize,
      cursor: '',
      direction: '',
      pageIndex: tab.pageIndex + 1
    });
  }

  function goToPreviousPage(tab: ObjectTab) {
    if (tab.data?.pagingStrategy === 'cursor') {
      void loadObjectTabPage(tab.id, {
        cursor: tab.previousCursor,
        direction: 'previous',
        pageIndex: Math.max(0, tab.pageIndex - 1)
      });
      return;
    }
    void loadObjectTabPage(tab.id, {
      offset: Math.max(0, tab.offset - tab.pageSize),
      cursor: '',
      direction: '',
      pageIndex: Math.max(0, tab.pageIndex - 1)
    });
  }

  function sortObjectTab(tab: ObjectTab, columnID: string, direction: SortDirection) {
    void loadObjectTabPage(tab.id, {
      sortColumn: columnID,
      sortDirection: direction,
      offset: 0,
      cursor: '',
      direction: '',
      pageIndex: 0
    });
  }

  function objectGridRows(tab: ObjectTab): GridRow[] {
    return (tab.data?.rows ?? []).map((row, index) => ({
      id: `${tab.id}:row:${tab.offset + index}`,
      cells: row
    }));
  }

  function startResize(event: PointerEvent) {
    event.preventDefault();
    isResizing = true;
    updatePaneSize(event.clientX);
    window.addEventListener('pointermove', resize);
    window.addEventListener('pointerup', stopResize);
  }

  function resize(event: PointerEvent) {
    updatePaneSize(event.clientX);
  }

  function stopResize() {
    isResizing = false;
    window.removeEventListener('pointermove', resize);
    window.removeEventListener('pointerup', stopResize);
  }

  function updatePaneSize(clientX: number) {
    if (!panelElement) {
      return;
    }

    const rect = panelElement.getBoundingClientRect();
    const minPercent = (minPaneWidth / rect.width) * 100;
    const maxPercent = 100 - minPercent;
    const nextPercent = ((clientX - rect.left) / rect.width) * 100;
    leftPanePercent = Math.min(maxPercent, Math.max(minPercent, nextPercent));
  }

  function resizeWithKeyboard(event: KeyboardEvent) {
    if (event.key !== 'ArrowLeft' && event.key !== 'ArrowRight') {
      return;
    }

    event.preventDefault();
    const delta = event.key === 'ArrowLeft' ? -4 : 4;
    leftPanePercent = Math.min(80, Math.max(15, leftPanePercent + delta));
  }

  onDestroy(stopResize);
</script>

{#if dataSource.driver === 'redis'}
  <RedisKeyBrowser {dataSource} />
{:else}
<section
  bind:this={panelElement}
  class:resizing={isResizing}
  class="data-panel"
  style={`--left-pane-percent: ${leftPanePercent}%`}
>
  <aside class="data-pane data-navigation" aria-label={$t.dataNavigation}>
    <header class="navigation-header">
      <div>
        <h2>{$t.objects}</h2>
        <p>{dataSource.database || dataSource.name}</p>
      </div>
      <Button
        aria-label={$t.reloadObjectList}
        className="refresh-button"
        size="icon"
        type="button"
        variant="ghost"
        on:click={() => void loadObjects(dataSource.id)}
      >
        <RefreshCw aria-hidden="true" size={15} />
      </Button>
    </header>

    {#if isLoadingObjects}
      <div class="pane-status">{$t.loading}</div>
    {:else if objectLoadError}
      <div class="pane-status error">{objectLoadError}</div>
    {:else}
      <nav class="object-list" aria-label={$t.objectList}>
        {#if collections.length > 0}
          <section>
            <h3>{$t.collections} <span>{collections.length}</span></h3>
            <ul>
              {#each collections as item}
                <li>
                  <button
                    class:selected={objectKind(selectedObject) === objectKind(item) &&
                      objectNamespace(selectedObject) === objectNamespace(item) &&
                      selectedObject?.name === item.name}
                    type="button"
                    on:click={() => selectObject(item)}
                    on:dblclick={() => void openObjectTab(item)}
                  >
                    <Table2 aria-hidden="true" size={15} />
                    <span>{objectLabel(item)}</span>
                  </button>
                </li>
              {/each}
            </ul>
          </section>
        {/if}

        <section>
          <h3>{$t.tables} <span>{tables.length}</span></h3>
          {#if tables.length > 0}
            <ul>
              {#each tables as item}
                <li>
                  <button
                    class:selected={objectKind(selectedObject) === objectKind(item) &&
                      objectNamespace(selectedObject) === objectNamespace(item) &&
                      selectedObject?.name === item.name}
                    type="button"
                    on:click={() => selectObject(item)}
                    on:dblclick={() => void openObjectTab(item)}
                  >
                    <Table2 aria-hidden="true" size={15} />
                    <span>{objectLabel(item)}</span>
                  </button>
                </li>
              {/each}
            </ul>
          {:else}
            <p class="empty">{$t.noTables}</p>
          {/if}
        </section>

        <section>
          <h3>{$t.views} <span>{views.length}</span></h3>
          {#if views.length > 0}
            <ul>
              {#each views as item}
                <li>
                  <button
                    class:selected={objectKind(selectedObject) === objectKind(item) &&
                      objectNamespace(selectedObject) === objectNamespace(item) &&
                      selectedObject?.name === item.name}
                    type="button"
                    on:click={() => selectObject(item)}
                    on:dblclick={() => void openObjectTab(item)}
                  >
                    <Eye aria-hidden="true" size={15} />
                    <span>{objectLabel(item)}</span>
                  </button>
                </li>
              {/each}
            </ul>
          {:else}
            <p class="empty">{$t.noViews}</p>
          {/if}
        </section>
      </nav>
    {/if}
  </aside>

  <button
    aria-label={$t.dataPaneResize}
    class="pane-resizer"
    type="button"
    on:keydown={resizeWithKeyboard}
    on:pointerdown={startResize}
  ></button>

  <section class="data-pane data-content" aria-label={$t.dataContent}>
    {#if objectTabs.length > 0}
      <Tabs
        value={activeObjectTabID}
        onValueChange={(value) => (activeObjectTabID = value)}
        className="object-tabs"
      >
        <TabsList aria-label={$t.objectDataTabs}>
          {#each objectTabs as tab}
            <div class="object-tab-trigger">
              <TabsTrigger value={tab.id}>
                <span>{tab.object.name}</span>
              </TabsTrigger>
              <button
                aria-label={formatMessage($t.closeTab, { name: tab.object.name })}
                class="object-tab-close"
                type="button"
                on:click={() => closeObjectTab(tab.id)}
              >
                <X aria-hidden="true" size={13} />
              </button>
            </div>
          {/each}
        </TabsList>

        {#each objectTabs as tab}
          <TabsContent value={tab.id}>
            <section class="object-data-panel" aria-label={formatMessage($t.objectData, { name: tab.object.name })}>
              <div class="data-control-bar">
                <div class="object-title">
                  <span>{objectTypeLabel(tab.object)}</span>
                  <strong>{objectNamespace(tab.object)}.{tab.object.name}</strong>
                </div>

                <div class="data-controls">
                  <label>
                    <span>{$t.pageSize}</span>
                    <Select
                      className="page-size-select"
                      value={String(tab.pageSize)}
                      on:change={(event) => handlePageSizeChange(tab, event)}
                    >
                      {#each pageSizeOptions as option}
                        <option value={String(option)}>{option}</option>
                      {/each}
                    </Select>
                  </label>

                  <div class="pagination">
                    <Button
                      aria-label={$t.previousPage}
                      disabled={tab.isLoading || tab.pageIndex <= 0}
                      size="icon"
                      type="button"
                      variant="outline"
                      on:click={() => goToPreviousPage(tab)}
                    >
                      <ChevronLeft aria-hidden="true" size={15} />
                    </Button>
                    <span>{tab.pageIndex + 1}</span>
                    <Button
                      aria-label={$t.nextPage}
                      disabled={tab.isLoading || !tab.data?.canGoNext}
                      size="icon"
                      type="button"
                      variant="outline"
                      on:click={() => goToNextPage(tab)}
                    >
                      <ChevronRight aria-hidden="true" size={15} />
                    </Button>
                  </div>
                </div>
              </div>

              {#if tab.error}
                <div class="pane-status error">{tab.error}</div>
              {:else if tab.isLoading && !tab.data}
                <div class="pane-status">{$t.loading}</div>
              {:else if tab.data}
                {#if tab.data.shape === 'document'}
                  <DocumentDataViewer
                    columns={tab.data.columns}
                    rows={tab.data.rows}
                    sortColumn={tab.sortColumn}
                    sortDirection={tab.sortDirection}
                    onSortChange={(columnID, direction) => sortObjectTab(tab, columnID, direction)}
                  />
                {:else}
                  <Grid
                    columns={tab.data.columns.map((column) => ({
                      id: column.name,
                      label: column.isKey ? `${column.name} key` : column.isIndexed ? `${column.name} idx` : column.name,
                      type: column.databaseType,
                      sortable: true,
                      sortDirection: tab.sortColumn === column.name ? tab.sortDirection : ''
                    }))}
                    rows={objectGridRows(tab)}
                    sortMode="server"
                    onSortChange={(columnID, direction) => sortObjectTab(tab, columnID, direction)}
                  />
                {/if}
              {/if}
            </section>
          </TabsContent>
        {/each}
      </Tabs>
    {:else if selectedObject}
      <div class="pane-placeholder">{$t.openObjectHint}</div>
    {:else}
      <div class="pane-placeholder">{$t.selectObjectHint}</div>
    {/if}
  </section>
</section>
{/if}

<style>
  .data-panel {
    display: grid;
    grid-template-columns: minmax(0, var(--left-pane-percent)) 8px minmax(0, 1fr);
    width: 100%;
    height: 100%;
    min-width: 0;
    min-height: 0;
    overflow: hidden;
    background: var(--background);
  }

  .data-panel.resizing {
    cursor: col-resize;
    user-select: none;
  }

  .data-pane {
    min-width: 0;
    min-height: 0;
    overflow: hidden;
  }

  .data-navigation {
    display: flex;
    flex-direction: column;
    border-right: 1px solid var(--border);
    background: var(--muted);
  }

  .data-content {
    background: var(--background);
  }

  .pane-resizer {
    position: relative;
    min-width: 8px;
    border: 0;
    padding: 0;
    cursor: col-resize;
    background: var(--background);
    outline: none;
  }

  .pane-resizer::before {
    position: absolute;
    top: 0;
    bottom: 0;
    left: 3px;
    width: 1px;
    background: var(--border);
    content: '';
  }

  .pane-resizer:hover::before,
  .pane-resizer:focus-visible::before,
  .data-panel.resizing .pane-resizer::before {
    left: 2px;
    width: 3px;
    background: var(--primary);
  }

  .pane-placeholder {
    padding: 14px;
    color: var(--muted-foreground);
    font-size: 13px;
  }

  .navigation-header {
    display: flex;
    align-items: center;
    justify-content: space-between;
    gap: 10px;
    border-bottom: 1px solid var(--border);
    padding: 10px 10px 10px 12px;
  }

  .navigation-header h2,
  .navigation-header p,
  .object-list h3,
  .object-list p,
  .object-list ul,
  .object-title strong {
    margin: 0;
  }

  .navigation-header h2 {
    color: var(--foreground);
    font-size: 13px;
    line-height: 1.35;
  }

  .navigation-header p {
    max-width: 180px;
    overflow: hidden;
    color: var(--muted-foreground);
    font-size: 12px;
    line-height: 1.35;
    text-overflow: ellipsis;
    white-space: nowrap;
  }

  :global(.refresh-button) {
    flex: 0 0 auto;
  }

  .pane-status {
    padding: 12px;
    color: var(--muted-foreground);
    font-size: 13px;
    line-height: 1.4;
  }

  .pane-status.error {
    color: var(--destructive);
  }

  .object-list {
    display: grid;
    align-content: start;
    gap: 14px;
    min-height: 0;
    overflow: auto;
    padding: 12px 8px 16px;
  }

  .object-list section {
    min-width: 0;
  }

  .object-list h3 {
    display: flex;
    align-items: center;
    justify-content: space-between;
    padding: 0 6px 6px;
    color: var(--muted-foreground);
    font-size: 12px;
    font-weight: 700;
    line-height: 1.35;
  }

  .object-list h3 span {
    color: var(--muted-foreground);
    font-size: 11px;
    font-weight: 600;
  }

  .object-list ul {
    display: grid;
    gap: 2px;
    list-style: none;
    padding: 0;
  }

  .object-list button {
    display: grid;
    grid-template-columns: 18px minmax(0, 1fr);
    align-items: center;
    width: 100%;
    min-height: 30px;
    border: 0;
    border-radius: var(--radius-sm);
    background: transparent;
    color: var(--foreground);
    cursor: pointer;
    font: inherit;
    font-size: 13px;
    gap: 6px;
    padding: 5px 7px;
    text-align: left;
  }

  .object-list button:hover,
  .object-list button.selected {
    background: var(--accent);
    color: var(--accent-foreground);
  }

  .object-list button span {
    min-width: 0;
    overflow: hidden;
    text-overflow: ellipsis;
    white-space: nowrap;
  }

  .empty {
    padding: 2px 6px;
    color: var(--muted-foreground);
    font-size: 12px;
  }

  :global(.object-tabs .tabs-list) {
    min-width: 0;
    overflow-x: auto;
    overflow-y: hidden;
  }

  .object-tab-trigger {
    display: inline-flex;
    align-items: center;
    min-width: 160px;
    max-width: 260px;
    border-right: 1px solid var(--border);
  }

  :global(.object-tab-trigger .tabs-trigger) {
    flex: 1 1 auto;
  }

  :global(.object-tab-trigger .tabs-trigger span) {
    min-width: 0;
    overflow: hidden;
    text-overflow: ellipsis;
    white-space: nowrap;
  }

  .object-tab-close {
    display: inline-flex;
    align-items: center;
    justify-content: center;
    flex: 0 0 28px;
    width: 28px;
    height: 28px;
    border: 0;
    border-radius: var(--radius-sm);
    background: transparent;
    color: var(--muted-foreground);
    cursor: pointer;
  }

  .object-tab-close:hover {
    background: var(--accent);
    color: var(--accent-foreground);
  }

  .object-data-panel {
    display: grid;
    grid-template-rows: auto minmax(0, 1fr);
    width: 100%;
    height: 100%;
    min-width: 0;
    min-height: 0;
    overflow: hidden;
    background: var(--background);
  }

  .data-control-bar {
    display: flex;
    align-items: center;
    justify-content: space-between;
    gap: 12px;
    min-height: 50px;
    border-bottom: 1px solid var(--border);
    padding: 8px 10px 8px 12px;
  }

  .object-title {
    display: grid;
    min-width: 0;
    gap: 3px;
  }

  .object-title span {
    color: var(--muted-foreground);
    font-size: 11px;
    font-weight: 700;
    line-height: 1.2;
  }

  .object-title strong {
    overflow: hidden;
    color: var(--foreground);
    font-size: 13px;
    line-height: 1.35;
    text-overflow: ellipsis;
    white-space: nowrap;
  }

  .data-controls {
    display: inline-flex;
    align-items: center;
    flex: 0 0 auto;
    gap: 12px;
  }

  .data-controls label {
    display: inline-flex;
    align-items: center;
    gap: 8px;
    color: var(--muted-foreground);
    font-size: 12px;
    font-weight: 700;
    white-space: nowrap;
  }

  :global(.page-size-select) {
    width: 86px;
    height: 30px;
    font-size: 13px;
  }

  .pagination {
    display: inline-flex;
    align-items: center;
    gap: 6px;
  }

  .pagination span {
    display: inline-flex;
    align-items: center;
    justify-content: center;
    min-width: 34px;
    color: var(--foreground);
    font-size: 13px;
    font-weight: 700;
  }

  :global(.button:disabled) {
    cursor: not-allowed;
    opacity: 0.45;
  }

  @media (max-width: 760px) {
    .data-control-bar {
      align-items: stretch;
      flex-direction: column;
    }

    .data-controls {
      justify-content: space-between;
    }
  }

</style>
