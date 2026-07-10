<script lang="ts">
  import type { ObjectField } from '$lib/api/dataSources';
  import Grid, {
    type GridCellSelection,
    type GridColumn,
    type GridRow
  } from '@toshis-lab/svelte-ui/Grid';
  import { t } from '$lib/i18n';

  type SortDirection = 'asc' | 'desc' | '';
  type DocumentRow = Record<string, unknown>;

  export let columns: ObjectField[] = [];
  export let rows: DocumentRow[] = [];
  export let sortColumn = '';
  export let sortDirection: SortDirection = '';
  export let onSortChange: (columnID: string, direction: SortDirection) => void = () => {};

  let selectedIndex = 0;
  let panelElement: HTMLElement;
  let leftPanePercent = 58;
  let isResizing = false;
  let selectedRowID = '';
  let selectedCell: { rowID: string; columnID: string } | null = null;

  const minPaneWidth = 220;

  $: documentColumns = resolveDocumentColumns(columns, rows, sortColumn, sortDirection);
  $: documentRows = resolveDocumentRows(rows);
  $: if (selectedIndex >= rows.length) {
    selectedIndex = Math.max(0, rows.length - 1);
  }
  $: selectedRowID = rows.length > 0 ? documentRowID(selectedIndex) : '';
  $: if (selectedRowID && documentColumns.length > 0) {
    const currentColumnExists = documentColumns.some((column) => column.id === selectedCell?.columnID);
    const columnID =
      currentColumnExists && selectedCell ? selectedCell.columnID : documentColumns[0].id;
    selectedCell = { rowID: selectedRowID, columnID };
  }
  $: selectedRow = rows[selectedIndex] ?? null;
  $: selectedJSON = selectedRow ? stringifyJSON(selectedRow) : '';

  function resolveDocumentColumns(
    sourceColumns: ObjectField[],
    sourceRows: DocumentRow[],
    activeSortColumn: string,
    activeSortDirection: SortDirection
  ): GridColumn[] {
    const topLevelColumns = sourceColumns.filter((column) => !column.path.includes('.'));
    const resolved =
      topLevelColumns.length > 0
        ? topLevelColumns.map((column) => ({
            id: column.name,
            label: column.displayName || column.name,
            type: column.databaseType || column.dataType
          }))
        : inferColumns(sourceRows);

    return orderColumns(resolved).map((column) => ({
      ...column,
      sortable: true,
      width: column.id === '_id' ? 220 : 180,
      sortDirection: activeSortColumn === column.id ? activeSortDirection : ''
    }));
  }

  function inferColumns(sourceRows: DocumentRow[]): GridColumn[] {
    const names = new Set<string>();
    for (const row of sourceRows) {
      for (const key of Object.keys(row)) {
        names.add(key);
      }
    }
    return Array.from(names).map((name) => ({ id: name, label: name }));
  }

  function orderColumns(sourceColumns: GridColumn[]) {
    return [...sourceColumns].sort((a, b) => {
      if (a.id === '_id') {
        return -1;
      }
      if (b.id === '_id') {
        return 1;
      }
      return a.label.localeCompare(b.label);
    });
  }

  function resolveDocumentRows(sourceRows: DocumentRow[]): GridRow[] {
    return sourceRows.map((row, index) => ({
      id: documentRowID(index),
      cells: row
    }));
  }

  function documentRowID(index: number) {
    return `document:${index}`;
  }

  function selectDocumentRow(rowID: string) {
    const index = documentRows.findIndex((row) => row.id === rowID);
    if (index === -1) {
      return;
    }
    selectedIndex = index;
  }

  function handleRowSelect(row: GridRow) {
    selectDocumentRow(row.id);
  }

  function handleCellSelect(selection: GridCellSelection) {
    selectedCell = { rowID: selection.rowID, columnID: selection.columnID };
    selectDocumentRow(selection.rowID);
  }

  function stringifyJSON(value: unknown) {
    try {
      return JSON.stringify(value, null, 2);
    } catch {
      return String(value);
    }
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
    leftPanePercent = Math.min(80, Math.max(20, leftPanePercent + delta));
  }
</script>

<section
  bind:this={panelElement}
  class:resizing={isResizing}
  class="document-viewer"
  style={`--document-left-pane-percent: ${leftPanePercent}%`}
>
  <section class="document-list" aria-label={$t.documentList}>
    {#if rows.length === 0 || documentColumns.length === 0}
      <div class="empty">{$t.noDocuments}</div>
    {:else}
      <div class="document-tree">
        <Grid
          columns={documentColumns}
          rows={documentRows}
          selectedCell={selectedCell}
          selectedRowID={selectedRowID}
          sortMode="server"
          treeColumn={documentColumns[0]?.id ?? ''}
          onCellSelect={handleCellSelect}
          onRowSelect={handleRowSelect}
          onSortChange={onSortChange}
        />
      </div>
    {/if}
  </section>

  <button
    aria-label={$t.documentResize}
    class="document-resizer"
    type="button"
    on:keydown={resizeWithKeyboard}
    on:pointerdown={startResize}
  ></button>

  <section class="document-detail" aria-label={$t.documentDetail}>
    {#if selectedRow}
      <pre>{selectedJSON}</pre>
    {:else}
      <div class="empty">{$t.selectDocument}</div>
    {/if}
  </section>
</section>

<style>
  .document-viewer {
    display: grid;
    grid-template-columns: minmax(0, var(--document-left-pane-percent)) 8px minmax(0, 1fr);
    width: 100%;
    height: 100%;
    min-width: 0;
    min-height: 0;
    overflow: hidden;
    background: var(--background);
  }

  .document-viewer.resizing {
    cursor: col-resize;
    user-select: none;
  }

  .document-list,
  .document-detail {
    min-width: 0;
    min-height: 0;
    overflow: hidden;
    background: var(--background);
  }

  .document-tree {
    width: 100%;
    height: 100%;
    min-width: 0;
    min-height: 0;
  }

  .document-resizer {
    position: relative;
    min-width: 8px;
    border: 0;
    padding: 0;
    cursor: col-resize;
    background: var(--background);
    outline: none;
  }

  .document-resizer::before {
    position: absolute;
    top: 0;
    bottom: 0;
    left: 3px;
    width: 1px;
    background: var(--border);
    content: '';
  }

  .document-resizer:hover::before,
  .document-resizer:focus-visible::before,
  .document-viewer.resizing .document-resizer::before {
    left: 2px;
    width: 3px;
    background: var(--primary);
  }

  .document-detail {
    border-left: 1px solid var(--border);
  }

  pre {
    box-sizing: border-box;
    width: 100%;
    height: 100%;
    margin: 0;
    overflow: auto;
    padding: 12px;
    color: var(--foreground);
    font-family:
      ui-monospace, SFMono-Regular, Menlo, Monaco, Consolas, 'Liberation Mono', 'Courier New',
      monospace;
    font-size: 12px;
    line-height: 1.5;
    tab-size: 2;
    white-space: pre-wrap;
    word-break: break-word;
  }

  .empty {
    display: flex;
    align-items: center;
    height: 100%;
    padding: 12px;
    color: var(--muted-foreground);
    font-size: 13px;
  }

</style>
