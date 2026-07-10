<script lang="ts" context="module">
  export type GridColumn = {
    id: string;
    label: string;
    type?: string;
    width?: number;
    minWidth?: number;
    maxWidth?: number;
    sortable?: boolean;
    sortDirection?: 'asc' | 'desc' | '';
  };

  export type GridRow = {
    id: string;
    parentId?: string;
    cells: Record<string, unknown>;
    depth?: number;
    hasChildren?: boolean;
    expanded?: boolean;
    selectable?: boolean;
  };

  export type GridCellSelection = {
    row: GridRow;
    rowID: string;
    rowIndex: number;
    column: GridColumn;
    columnID: string;
    columnIndex: number;
    value: unknown;
  };

  export type GridSortMode = 'none' | 'client' | 'server';
</script>

<script lang="ts">
  import { ChevronRight } from '@lucide/svelte';
  import { onDestroy, onMount, tick } from 'svelte';
  import { formatMessage, t } from '$lib/i18n';

  export let columns: GridColumn[] = [];
  export let rows: GridRow[] = [];
  export let treeColumn = columns[0]?.id ?? '';
  export let selectedRowID = '';
  export let selectedCell: { rowID: string; columnID: string } | null = null;
  export let sortMode: GridSortMode = 'none';
  export let onRowSelect: (row: GridRow) => void = () => {};
  export let onCellSelect: (selection: GridCellSelection) => void = () => {};
  export let onSortChange: (columnID: string, direction: 'asc' | 'desc' | '') => void = () => {};
  export let onColumnResize: (columnID: string, width: number) => void = () => {};

  let expandedRowIDs = new Set<string>();
  let columnWidths: Record<string, number> = {};
  let cellElements: Record<string, HTMLElement> = {};
  let gridElement: HTMLElement;
  let headerElement: HTMLElement;
  let bodyElement: HTMLElement;
  let resizingColumnID = '';
  let resizeStartX = 0;
  let resizeStartWidth = 0;
  let resizePointerID: number | null = null;
  let clientSortColumnID = '';
  let clientSortDirection: 'asc' | 'desc' | '' = '';

  $: normalizedRows = normalizeRows(rows);
  $: activeSortColumnID =
    sortMode === 'client' ? clientSortColumnID : columns.find((column) => column.sortDirection)?.id ?? '';
  $: activeSortDirection =
    sortMode === 'client'
      ? clientSortDirection
      : columns.find((column) => column.id === activeSortColumnID)?.sortDirection ?? '';
  $: displayColumns = resolveDisplayColumns(columns, activeSortColumnID, activeSortDirection);
  $: sortedRows = sortMode === 'client' ? sortRows(normalizedRows, activeSortColumnID, activeSortDirection) : normalizedRows;
  $: visibleRows = resolveVisibleRows(sortedRows, expandedRowIDs);
  $: columnTemplate = columns
    .map((column) => `${columnWidths[column.id] ?? column.width ?? 180}px`)
    .join(' ');

  onDestroy(() => {
    stopColumnResize();
  });

  onMount(() => {
    const wheelTarget = gridElement;
    wheelTarget?.addEventListener('wheel', handleWheel, { passive: false });
    return () => {
      wheelTarget?.removeEventListener('wheel', handleWheel);
    };
  });

  function normalizeRows(sourceRows: GridRow[]) {
    return sourceRows.map((row) => ({
      ...row,
      depth: row.depth ?? 0,
      expanded: row.expanded ?? expandedRowIDs.has(row.id),
      selectable: row.selectable ?? true
    }));
  }

  function resolveDisplayColumns(
    sourceColumns: GridColumn[],
    activeColumnID: string,
    activeDirection: 'asc' | 'desc' | ''
  ): GridColumn[] {
    if (sortMode === 'none') {
      return sourceColumns.map((column) => ({ ...column, sortDirection: '' }));
    }
    if (sortMode === 'server') {
      return sourceColumns;
    }
    return sourceColumns.map((column) => ({
      ...column,
      sortDirection: column.id === activeColumnID ? activeDirection : ('' as const)
    }));
  }

  function sortRows(sourceRows: GridRow[], columnID: string, direction: 'asc' | 'desc' | '') {
    if (!columnID || !direction) {
      return sourceRows;
    }

    const rowIndexByID = new Map(sourceRows.map((row, index) => [row.id, index]));
    const childrenByParent = new Map<string, GridRow[]>();
    const rootRows: GridRow[] = [];

    for (const row of sourceRows) {
      const key = row.parentId ?? '';
      if (row.parentId) {
        const siblings = childrenByParent.get(key) ?? [];
        siblings.push(row);
        childrenByParent.set(key, siblings);
      } else {
        rootRows.push(row);
      }
    }

    const compareRows = (a: GridRow, b: GridRow) => {
      const result = compareValues(a.cells[columnID], b.cells[columnID]);
      if (result !== 0) {
        return direction === 'asc' ? result : -result;
      }
      return (rowIndexByID.get(a.id) ?? 0) - (rowIndexByID.get(b.id) ?? 0);
    };

    rootRows.sort(compareRows);
    for (const siblings of childrenByParent.values()) {
      siblings.sort(compareRows);
    }

    const out: GridRow[] = [];
    const append = (row: GridRow) => {
      out.push(row);
      for (const child of childrenByParent.get(row.id) ?? []) {
        append(child);
      }
    };

    for (const row of rootRows) {
      append(row);
    }
    return out;
  }

  function resolveVisibleRows(sourceRows: GridRow[], expandedIDs: Set<string>) {
    const childrenByParent = new Map<string, GridRow[]>();
    const rootRows: GridRow[] = [];

    for (const row of sourceRows) {
      if (!row.parentId) {
        rootRows.push(row);
        continue;
      }
      const siblings = childrenByParent.get(row.parentId) ?? [];
      siblings.push(row);
      childrenByParent.set(row.parentId, siblings);
    }

    const out: GridRow[] = [];
    const visit = (row: GridRow, depth: number) => {
      const children = childrenByParent.get(row.id) ?? [];
      const hasChildren = row.hasChildren ?? children.length > 0;
      out.push({ ...row, depth, hasChildren, expanded: expandedIDs.has(row.id) });
      if (!hasChildren || !expandedIDs.has(row.id)) {
        return;
      }
      for (const child of children) {
        visit(child, depth + 1);
      }
    };

    for (const row of rootRows) {
      visit(row, row.depth ?? 0);
    }
    return out;
  }

  function toggleRow(row: GridRow) {
    if (!row.hasChildren) {
      return;
    }
    const next = new Set(expandedRowIDs);
    if (next.has(row.id)) {
      next.delete(row.id);
    } else {
      next.add(row.id);
    }
    expandedRowIDs = next;
  }

  function selectRow(row: GridRow) {
    if (row.selectable === false) {
      return;
    }
    selectedRowID = row.id;
    onRowSelect(row);
  }

  function selectCell(row: GridRow, column: GridColumn, rowIndex: number, columnIndex: number) {
    if (row.selectable === false) {
      return;
    }
    selectedCell = { rowID: row.id, columnID: column.id };
    selectRow(row);
    onCellSelect({
      row,
      rowID: row.id,
      rowIndex,
      column,
      columnID: column.id,
      columnIndex,
      value: row.cells[column.id]
    });
    void focusCell(row.id, column.id);
  }

  function moveCellSelection(rowIndex: number, columnIndex: number, rowDelta: number, columnDelta: number) {
    if (visibleRows.length === 0 || columns.length === 0) {
      return;
    }
    let nextRowIndex = clamp(rowIndex + rowDelta, 0, visibleRows.length - 1);
    const nextColumnIndex = clamp(columnIndex + columnDelta, 0, columns.length - 1);

    while (visibleRows[nextRowIndex]?.selectable === false && nextRowIndex !== rowIndex) {
      nextRowIndex += rowDelta === 0 ? 1 : Math.sign(rowDelta);
      nextRowIndex = clamp(nextRowIndex, 0, visibleRows.length - 1);
      if (nextRowIndex === 0 || nextRowIndex === visibleRows.length - 1) {
        break;
      }
    }

    const nextRow = visibleRows[nextRowIndex];
    const nextColumn = columns[nextColumnIndex];
    if (nextRow && nextColumn) {
      selectCell(nextRow, nextColumn, nextRowIndex, nextColumnIndex);
    }
  }

  function handleCellKeydown(
    event: KeyboardEvent,
    row: GridRow,
    column: GridColumn,
    rowIndex: number,
    columnIndex: number
  ) {
    const current = currentCellIndex(rowIndex, columnIndex);
    if (event.key === 'Enter' || event.key === ' ') {
      event.preventDefault();
      selectCell(row, column, current.rowIndex, current.columnIndex);
      return;
    }
    if (event.key === 'ArrowUp') {
      event.preventDefault();
      moveCellSelection(current.rowIndex, current.columnIndex, -1, 0);
      return;
    }
    if (event.key === 'ArrowDown') {
      event.preventDefault();
      moveCellSelection(current.rowIndex, current.columnIndex, 1, 0);
      return;
    }
    if (event.key === 'ArrowLeft') {
      event.preventDefault();
      if (current.columnIndex === 0 && columns[current.columnIndex]?.id === treeColumn) {
        toggleOrMoveLeft(visibleRows[current.rowIndex] ?? row, current.rowIndex, current.columnIndex);
        return;
      }
      moveCellSelection(current.rowIndex, current.columnIndex, 0, -1);
      return;
    }
    if (event.key === 'ArrowRight') {
      event.preventDefault();
      const currentRow = visibleRows[current.rowIndex] ?? row;
      const currentColumn = columns[current.columnIndex] ?? column;
      if (currentColumn.id === treeColumn && currentRow.hasChildren && !currentRow.expanded) {
        toggleRow(currentRow);
        return;
      }
      moveCellSelection(current.rowIndex, current.columnIndex, 0, 1);
    }
  }

  function currentCellIndex(defaultRowIndex: number, defaultColumnIndex: number) {
    if (!selectedCell) {
      return { rowIndex: defaultRowIndex, columnIndex: defaultColumnIndex };
    }
    const selectedRowIndex = visibleRows.findIndex((row) => row.id === selectedCell?.rowID);
    const selectedColumnIndex = columns.findIndex((column) => column.id === selectedCell?.columnID);
    return {
      rowIndex: selectedRowIndex === -1 ? defaultRowIndex : selectedRowIndex,
      columnIndex: selectedColumnIndex === -1 ? defaultColumnIndex : selectedColumnIndex
    };
  }

  function toggleOrMoveLeft(row: GridRow, rowIndex: number, columnIndex: number) {
    if (row.hasChildren && row.expanded) {
      toggleRow(row);
      return;
    }
    moveCellSelection(rowIndex, columnIndex, 0, -1);
  }

  function changeSort(column: GridColumn) {
    if (!column.sortable || sortMode === 'none') {
      return;
    }
    const current = sortMode === 'client' && clientSortColumnID === column.id ? clientSortDirection : column.sortDirection ?? '';
    const next = current === 'asc' ? 'desc' : current === 'desc' ? '' : 'asc';
    if (sortMode === 'client') {
      clientSortColumnID = next ? column.id : '';
      clientSortDirection = next;
    }
    onSortChange(column.id, next);
  }

  function cellValue(row: GridRow, column: GridColumn) {
    return formatValue(row.cells[column.id]);
  }

  function cellSelected(row: GridRow, column: GridColumn) {
    return selectedCell?.rowID === row.id && selectedCell?.columnID === column.id;
  }

  async function focusCell(rowID: string, columnID: string) {
    await tick();
    cellElements[cellKey(rowID, columnID)]?.focus();
  }

  function cellKey(rowID: string, columnID: string) {
    return `${rowID}\u001f${columnID}`;
  }

  function columnWidth(column: GridColumn) {
    return columnWidths[column.id] ?? column.width ?? 180;
  }

  function columnMinWidth(column: GridColumn) {
    return column.minWidth ?? 72;
  }

  function columnMaxWidth(column: GridColumn) {
    return column.maxWidth ?? 720;
  }

  function startColumnResize(event: PointerEvent, column: GridColumn) {
    event.preventDefault();
    event.stopPropagation();
    resizingColumnID = column.id;
    resizeStartX = event.clientX;
    resizeStartWidth = columnWidth(column);
    resizePointerID = event.pointerId;
    const target = event.currentTarget;
    if (target instanceof HTMLElement) {
      target.setPointerCapture(event.pointerId);
    }
    window.addEventListener('pointermove', resizeColumn);
    window.addEventListener('pointerup', stopColumnResize, { once: true });
    document.body.classList.add('tree-grid-resizing');
  }

  function resizeColumn(event: PointerEvent) {
    if (resizePointerID !== null && event.pointerId !== resizePointerID) {
      return;
    }
    const column = columns.find((item) => item.id === resizingColumnID);
    if (!column) {
      return;
    }
    const nextWidth = clamp(
      resizeStartWidth + event.clientX - resizeStartX,
      columnMinWidth(column),
      columnMaxWidth(column)
    );
    columnWidths = { ...columnWidths, [column.id]: nextWidth };
    onColumnResize(column.id, nextWidth);
  }

  function stopColumnResize() {
    window.removeEventListener('pointermove', resizeColumn);
    resizingColumnID = '';
    resizePointerID = null;
    document.body.classList.remove('tree-grid-resizing');
  }

  function autoFitColumnWidth(column: GridColumn) {
    const headerWidth = measureTextWidth(column.label) + 28;
    const cellWidth = normalizedRows.reduce((maxWidth, row) => {
      const valueWidth = measureTextWidth(cellValue(row, column)) + 16;
      const treeOffset = column.id === treeColumn ? 20 + (row.depth ?? 0) * 16 : 0;
      return Math.max(maxWidth, valueWidth + treeOffset);
    }, 0);
    const nextWidth = clamp(
      Math.ceil(Math.max(headerWidth, cellWidth)),
      columnMinWidth(column),
      columnMaxWidth(column)
    );
    columnWidths = { ...columnWidths, [column.id]: nextWidth };
    onColumnResize(column.id, nextWidth);
  }

  function syncHeaderScroll() {
    if (!headerElement || !bodyElement) {
      return;
    }
    headerElement.scrollLeft = bodyElement.scrollLeft;
  }

  function handleWheel(event: WheelEvent) {
    if (!bodyElement) {
      return;
    }

    const horizontalDelta = event.deltaX || (event.shiftKey ? event.deltaY : 0);
    if (horizontalDelta === 0) {
      return;
    }

    const previousScrollLeft = bodyElement.scrollLeft;
    bodyElement.scrollLeft += horizontalDelta;
    syncHeaderScroll();

    if (bodyElement.scrollLeft !== previousScrollLeft) {
      event.preventDefault();
    }
  }

  function measureTextWidth(value: string) {
    if (typeof document === 'undefined') {
      return value.length * 8;
    }
    const canvas = document.createElement('canvas');
    const context = canvas.getContext('2d');
    if (!context) {
      return value.length * 8;
    }
    context.font = getComputedStyle(document.body).font || '12px sans-serif';
    return context.measureText(value).width;
  }

  function clamp(value: number, min: number, max: number) {
    return Math.max(min, Math.min(max, value));
  }

  function compareValues(left: unknown, right: unknown) {
    if (left === right) {
      return 0;
    }
    if (left === null || left === undefined || left === '') {
      return 1;
    }
    if (right === null || right === undefined || right === '') {
      return -1;
    }

    const leftNumber = numericValue(left);
    const rightNumber = numericValue(right);
    if (leftNumber !== null && rightNumber !== null) {
      return leftNumber - rightNumber;
    }

    if (left instanceof Date && right instanceof Date) {
      return left.getTime() - right.getTime();
    }

    if (typeof left === 'boolean' && typeof right === 'boolean') {
      return Number(left) - Number(right);
    }

    return formatValue(left).localeCompare(formatValue(right), undefined, {
      numeric: true,
      sensitivity: 'base'
    });
  }

  function numericValue(value: unknown) {
    if (typeof value === 'number' && Number.isFinite(value)) {
      return value;
    }
    if (typeof value !== 'string' || value.trim() === '') {
      return null;
    }
    const parsed = Number(value);
    return Number.isFinite(parsed) ? parsed : null;
  }

  function formatValue(value: unknown) {
    if (value === null || value === undefined) {
      return '';
    }
    if (typeof value === 'object') {
      try {
        return JSON.stringify(value);
      } catch {
        return String(value);
      }
    }
    return String(value);
  }
</script>

<section bind:this={gridElement} class="tree-grid" style={`--tree-grid-columns: ${columnTemplate}`}>
  {#if columns.length === 0}
    <div class="empty">{$t.noColumns}</div>
  {:else}
    <div bind:this={headerElement} class="tree-grid-header">
      <div class="tree-grid-header-inner" role="row">
        {#each displayColumns as column}
          <div class="tree-grid-header-cell" role="columnheader">
            <button
              class:sortable={column.sortable}
              disabled={!column.sortable}
              type="button"
              on:click={() => changeSort(column)}
            >
              <span>{column.label}</span>
              {#if column.sortDirection}
                <small>{column.sortDirection}</small>
              {/if}
            </button>
            <button
              aria-label={formatMessage($t.resizeColumn, { name: column.label })}
              class:active={resizingColumnID === column.id}
              class="column-resizer"
              type="button"
              title={$t.resizeColumnTitle}
              on:dblclick|stopPropagation={() => autoFitColumnWidth(column)}
              on:pointerdown={(event) => startColumnResize(event, column)}
            ></button>
          </div>
        {/each}
      </div>
    </div>

    <div bind:this={bodyElement} class="tree-grid-body" on:scroll={syncHeaderScroll}>
      <div class="tree-grid-body-inner">
        {#if visibleRows.length === 0}
          <div class="empty">{$t.noRows}</div>
        {:else}
          {#each visibleRows as row, rowIndex}
            <div
              class:selected={selectedRowID === row.id}
              class:disabled={row.selectable === false}
              role="row"
              tabindex="-1"
            >
              {#each displayColumns as column, columnIndex}
                <span
                  bind:this={cellElements[cellKey(row.id, column.id)]}
                  class:selected={cellSelected(row, column)}
                  class="tree-grid-cell"
                  role="gridcell"
                  tabindex={row.selectable === false ? -1 : cellSelected(row, column) ? 0 : -1}
                  title={cellValue(row, column)}
                  on:click|stopPropagation={() => selectCell(row, column, rowIndex, columnIndex)}
                  on:keydown={(event) => handleCellKeydown(event, row, column, rowIndex, columnIndex)}
                >
                  {#if column.id === treeColumn}
                    <span class="tree-cell" style={`--tree-depth: ${row.depth ?? 0}`}>
                      {#if row.hasChildren}
                        <button
                          aria-label={row.expanded ? $t.collapse : $t.expand}
                          class:expanded={row.expanded}
                          class="tree-toggle"
                          type="button"
                          on:click|stopPropagation={() => toggleRow(row)}
                        >
                          <ChevronRight aria-hidden="true" size={14} />
                        </button>
                      {:else}
                        <span class="tree-toggle-spacer"></span>
                      {/if}
                      <span>{cellValue(row, column)}</span>
                    </span>
                  {:else}
                    {cellValue(row, column)}
                  {/if}
                </span>
              {/each}
            </div>
          {/each}
        {/if}
      </div>
    </div>
  {/if}
</section>

<style>
  .tree-grid {
    display: grid;
    grid-template-rows: auto minmax(0, 1fr);
    width: 100%;
    height: 100%;
    min-width: 0;
    min-height: 0;
    overflow: hidden;
    background: var(--background);
    color: var(--foreground);
  }

  .tree-grid-header-inner,
  .tree-grid-body-inner > div {
    display: grid;
    grid-template-columns: var(--tree-grid-columns);
    width: max-content;
    min-width: 100%;
  }

  .tree-grid-header {
    width: 100%;
    min-width: 0;
    overflow: hidden;
    border-bottom: 1px solid var(--border);
    background: var(--muted);
  }

  .tree-grid-header-inner {
    min-height: 32px;
  }

  .tree-grid-header-cell {
    position: relative;
    display: flex;
    align-items: stretch;
    min-width: 0;
    border-right: 1px solid var(--border);
  }

  .tree-grid-header-cell > button:first-child {
    display: flex;
    align-items: center;
    justify-content: space-between;
    gap: 8px;
    height: 32px;
    width: 100%;
    min-width: 0;
    border: 0;
    padding: 0 12px 0 8px;
    background: transparent;
    color: var(--foreground);
    cursor: default;
    font: inherit;
    font-size: 12px;
    font-weight: 700;
    text-align: left;
  }

  .tree-grid-header-cell > button:first-child.sortable {
    cursor: pointer;
  }

  .tree-grid-header-cell > button:first-child:disabled {
    opacity: 1;
  }

  .column-resizer {
    position: absolute;
    top: 0;
    right: -4px;
    z-index: 3;
    width: 8px;
    height: 100%;
    border: 0;
    border-left: 1px solid transparent;
    border-right: 1px solid transparent;
    padding: 0;
    background: transparent;
    cursor: col-resize;
    touch-action: none;
  }

  .column-resizer:hover,
  .column-resizer.active {
    border-left-color: var(--primary);
    border-right-color: var(--primary);
    background: color-mix(in srgb, var(--primary) 12%, transparent);
  }

  :global(body.tree-grid-resizing) {
    cursor: col-resize;
    user-select: none;
  }

  .tree-grid-header span,
  .tree-grid-cell,
  .tree-cell > span {
    min-width: 0;
    overflow: hidden;
    text-overflow: ellipsis;
    white-space: nowrap;
  }

  .tree-grid-header small {
    color: var(--muted-foreground);
    font-size: 10px;
    font-weight: 700;
  }

  .tree-grid-body {
    min-width: 0;
    min-height: 0;
    overflow: auto;
    overscroll-behavior-x: contain;
  }

  .tree-grid-body-inner {
    width: max-content;
    min-width: 100%;
  }

  .tree-grid-body-inner > div {
    min-height: 30px;
    border: 0;
    border-bottom: 1px solid var(--border);
    padding: 0;
    background: transparent;
    color: var(--foreground);
    cursor: pointer;
    font: inherit;
    text-align: left;
  }

  .tree-grid-body-inner > div:hover,
  .tree-grid-body-inner > div.selected {
    background: var(--accent);
    color: var(--accent-foreground);
  }

  .tree-grid-body-inner > div.disabled {
    cursor: default;
  }

  .tree-grid-cell {
    display: flex;
    align-items: center;
    min-width: 0;
    border-right: 1px solid var(--border);
    padding: 0 8px;
    font-size: 12px;
    line-height: 1.35;
  }

  .tree-grid-cell.selected {
    outline: 2px solid var(--primary);
    outline-offset: -2px;
    background: color-mix(in srgb, var(--primary) 10%, transparent);
  }

  .tree-grid-cell:focus-visible {
    outline: 2px solid var(--primary);
    outline-offset: -2px;
  }

  .tree-cell {
    display: grid;
    grid-template-columns: 20px minmax(0, 1fr);
    align-items: center;
    min-width: 0;
    width: 100%;
    padding-left: calc(var(--tree-depth) * 16px);
  }

  .tree-toggle,
  .tree-toggle-spacer {
    display: inline-flex;
    align-items: center;
    justify-content: center;
    width: 20px;
    height: 24px;
    border: 0;
    padding: 0;
    background: transparent;
    color: inherit;
  }

  .tree-toggle {
    cursor: pointer;
  }

  :global(.tree-toggle svg) {
    transition: transform 120ms ease;
  }

  :global(.tree-toggle.expanded svg) {
    transform: rotate(90deg);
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
