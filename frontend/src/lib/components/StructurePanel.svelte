<script lang="ts">
  import { Eye, KeyRound, RefreshCw, Table2 } from '@lucide/svelte';
  import { onDestroy } from 'svelte';
  import {
    getObjectStructure,
    listDataObjects,
    type DataObject,
    type ObjectStructure
  } from '$lib/api/dataSources';
  import type { DataSourceFormValue } from '$lib/components/DataSourceForm.svelte';
  import Grid, { type GridColumn, type GridRow } from '@toshis-lab/svelte-ui/Grid';
  import Button from '$lib/components/ui/Button.svelte';
  import { t } from '$lib/i18n';

  export let dataSource: DataSourceFormValue;

  let panelElement: HTMLElement;
  let leftPanePercent = 28;
  let isResizing = false;
  let objects: DataObject[] = [];
  let selectedObject: DataObject | null = null;
  let structure: ObjectStructure | null = null;
  let isLoadingObjects = false;
  let isLoadingStructure = false;
  let objectLoadError = '';
  let structureLoadError = '';
  let loadSequence = 0;
  let structureSequence = 0;
  const minPaneWidth = 180;

  $: documentFieldColumns = [
    { id: 'name', label: $t.field, width: 260 },
    { id: 'type', label: $t.type, width: 140 },
    { id: 'path', label: 'Path', width: 320 },
    { id: 'indexed', label: 'Index', width: 90 },
    { id: 'nullable', label: 'NULL', width: 90 }
  ] satisfies GridColumn[];

  $: tables = objects.filter((item) => objectKind(item) === 'table');
  $: views = objects.filter((item) => objectKind(item) === 'view');
  $: collections = objects.filter((item) => objectKind(item) === 'collection');
  $: documentFieldRows = structure ? buildDocumentFieldRows(structure) : [];
  $: if (dataSource?.id) {
    void loadObjects(dataSource.id);
  }

  async function loadObjects(dataSourceID: string) {
    const sequence = ++loadSequence;
    isLoadingObjects = true;
    objectLoadError = '';
    structureLoadError = '';
    selectedObject = null;
    structure = null;

    try {
      const items = await listDataObjects(dataSourceID);
      if (sequence !== loadSequence) {
        return;
      }
      objects = items;
      selectedObject = items[0] ?? null;
      if (selectedObject) {
        await loadStructure(selectedObject);
      }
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

  async function selectObject(item: DataObject) {
    selectedObject = item;
    await loadStructure(item);
  }

  async function loadStructure(item: DataObject) {
    const sequence = ++structureSequence;
    isLoadingStructure = true;
    structureLoadError = '';

    try {
      const nextStructure = await getObjectStructure(dataSource.id, item);
      if (sequence !== structureSequence) {
        return;
      }
      structure = nextStructure;
    } catch (err) {
      if (sequence !== structureSequence) {
        return;
      }
      structure = null;
      structureLoadError = err instanceof Error ? err.message : $t.structureLoadFailed;
    } finally {
      if (sequence === structureSequence) {
        isLoadingStructure = false;
      }
    }
  }

  function objectSelected(item: DataObject) {
    return (
      objectKind(selectedObject) === objectKind(item) &&
      objectNamespace(selectedObject) === objectNamespace(item) &&
      selectedObject?.name === item.name
    );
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

  function objectTypeLabel(item: DataObject | null | undefined) {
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

  function keyTarget(key: ObjectStructure['keys'][number]) {
    if (!key.referencedObject) {
      return '-';
    }
    const objectName = key.referencedSchema
      ? `${key.referencedSchema}.${key.referencedObject}`
      : key.referencedObject;
    return `${objectName} (${key.referencedColumns.join(', ')})`;
  }

  function isDocumentStructure(item: ObjectStructure) {
    return objectKind(item.object) === 'collection' || dataSource.driver === 'mongodb';
  }

  function buildDocumentFieldRows(item: ObjectStructure): GridRow[] {
    const fields = item.fields.length > 0 ? item.fields : item.columns;
    const fieldPathSet = new Set(fields.map((field) => field.path || field.name).filter(Boolean));
    const indexedPathSet = new Set(item.indexes.flatMap((index) => index.columns));
    const parentPathSet = new Set<string>();

    for (const field of fields) {
      const path = field.path || field.name;
      const parentPath = documentFieldParentPath(path, fieldPathSet);
      if (parentPath) {
        parentPathSet.add(parentPath);
      }
    }

    return fields.map((field) => {
      const path = field.path || field.name;
      const parentPath = documentFieldParentPath(path, fieldPathSet);

      return {
        id: path,
        parentId: parentPath || undefined,
        hasChildren: parentPathSet.has(path),
        expanded: true,
        cells: {
          name: documentFieldName(path),
          type: field.databaseType || field.dataType || '-',
          path,
          indexed: indexedPathSet.has(path) ? 'YES' : '',
          nullable: field.nullable ? 'YES' : 'NO'
        }
      };
    });
  }

  function documentFieldParentPath(path: string, fieldPathSet: Set<string>) {
    const dotIndex = path.lastIndexOf('.');
    if (dotIndex <= 0) {
      return '';
    }
    const parentPath = path.slice(0, dotIndex);
    return fieldPathSet.has(parentPath) ? parentPath : '';
  }

  function documentFieldName(path: string) {
    const dotIndex = path.lastIndexOf('.');
    return dotIndex === -1 ? path : path.slice(dotIndex + 1);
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

<section
  bind:this={panelElement}
  class:resizing={isResizing}
  class="structure-panel"
  style={`--structure-left-pane-percent: ${leftPanePercent}%`}
>
  <aside class="structure-navigation" aria-label={$t.structureNavigation}>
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
                    class:selected={objectSelected(item)}
                    type="button"
                    on:click={() => void selectObject(item)}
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
                    class:selected={objectSelected(item)}
                    type="button"
                    on:click={() => void selectObject(item)}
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
                    class:selected={objectSelected(item)}
                    type="button"
                    on:click={() => void selectObject(item)}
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
    aria-label={$t.structurePaneResize}
    class="pane-resizer"
    type="button"
    on:keydown={resizeWithKeyboard}
    on:pointerdown={startResize}
  ></button>

  <section class="structure-content" aria-label={$t.structureContent}>
    {#if structureLoadError}
      <div class="pane-status error">{structureLoadError}</div>
    {:else if isLoadingStructure && !structure}
      <div class="pane-status">{$t.loading}</div>
    {:else if structure}
      <header class="structure-header">
        <div>
          <span>{objectTypeLabel(structure.object)}</span>
          <h2>{objectNamespace(structure.object)}.{structure.object.name}</h2>
        </div>
        <Button
          aria-label={$t.reloadStructure}
          size="icon"
          type="button"
          variant="outline"
          on:click={() => selectedObject && void loadStructure(selectedObject)}
        >
          <RefreshCw aria-hidden="true" size={15} />
        </Button>
      </header>

      <div class:document-structure={isDocumentStructure(structure)} class="structure-sections">
        {#if isDocumentStructure(structure)}
          <section class="metadata-section document-fields-section">
            <h3>{$t.inferredFields} <span>{documentFieldRows.length}</span></h3>
            <div class="document-tree-shell">
              <Grid columns={documentFieldColumns} rows={documentFieldRows} treeColumn="name" />
            </div>
          </section>
        {:else}
          <section class="metadata-section">
            <h3>{$t.fields} <span>{structure.columns.length}</span></h3>
            <div class="table-scroll">
              <table>
                <thead>
                  <tr>
                    <th>#</th>
                    <th>{$t.name}</th>
                    <th>{$t.type}</th>
                    <th>NULL</th>
                    <th>{$t.defaultValue}</th>
                  </tr>
                </thead>
                <tbody>
                  {#each structure.columns as column}
                    <tr>
                      <td>{column.position}</td>
                      <td><strong>{column.name}</strong></td>
                      <td>{column.databaseType}</td>
                      <td>{column.nullable ? 'YES' : 'NO'}</td>
                      <td>{column.defaultValue || '-'}</td>
                    </tr>
                  {/each}
                </tbody>
              </table>
            </div>
          </section>
        {/if}

        <section class="metadata-section">
          <h3>{$t.indexes} <span>{structure.indexes.length}</span></h3>
          {#if structure.indexes.length > 0}
            <div class="table-scroll compact">
              <table>
                <thead>
                  <tr>
                    <th>{$t.name}</th>
                    <th>{$t.columns}</th>
                    <th>{$t.attributes}</th>
                  </tr>
                </thead>
                <tbody>
                  {#each structure.indexes as index}
                    <tr>
                      <td><strong>{index.name}</strong></td>
                      <td>{index.columns.join(', ')}</td>
                      <td>
                        <span class:primary={index.primary} class="badge">
                          {index.primary ? 'PRIMARY' : index.unique ? 'UNIQUE' : 'INDEX'}
                        </span>
                      </td>
                    </tr>
                  {/each}
                </tbody>
              </table>
            </div>
          {:else}
            <p class="empty-block">{$t.noIndexes}</p>
          {/if}
        </section>

        <section class="metadata-section">
          <h3>{$t.keys} <span>{structure.keys.length}</span></h3>
          {#if structure.keys.length > 0}
            <div class="table-scroll compact">
              <table>
                <thead>
                  <tr>
                    <th>{$t.name}</th>
                    <th>{$t.kind}</th>
                    <th>{$t.columns}</th>
                    <th>{$t.reference}</th>
                  </tr>
                </thead>
                <tbody>
                  {#each structure.keys as key}
                    <tr>
                      <td>
                        <span class="key-name">
                          <KeyRound aria-hidden="true" size={14} />
                          <strong>{key.name}</strong>
                        </span>
                      </td>
                      <td>{key.type}</td>
                      <td>{key.columns.join(', ')}</td>
                      <td>{keyTarget(key)}</td>
                    </tr>
                  {/each}
                </tbody>
              </table>
            </div>
          {:else}
            <p class="empty-block">{$t.noKeys}</p>
          {/if}
        </section>
      </div>
    {:else}
      <div class="pane-placeholder">{$t.selectObjectHint}</div>
    {/if}
  </section>
</section>

<style>
  .structure-panel {
    display: grid;
    grid-template-columns: minmax(0, var(--structure-left-pane-percent)) 8px minmax(0, 1fr);
    width: 100%;
    height: 100%;
    min-width: 0;
    min-height: 0;
    overflow: hidden;
    background: var(--background);
  }

  .structure-panel.resizing {
    cursor: col-resize;
    user-select: none;
  }

  .structure-navigation,
  .structure-content {
    min-width: 0;
    min-height: 0;
    overflow: hidden;
  }

  .structure-navigation {
    display: flex;
    flex-direction: column;
    border-right: 1px solid var(--border);
    background: var(--muted);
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
  .structure-panel.resizing .pane-resizer::before {
    left: 2px;
    width: 3px;
    background: var(--ring);
  }

  .structure-content {
    display: grid;
    grid-template-rows: auto minmax(0, 1fr);
  }

  .navigation-header,
  .structure-header {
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
  .structure-header h2,
  .metadata-section h3,
  .empty-block {
    margin: 0;
  }

  .navigation-header h2 {
    color: var(--foreground);
    font-size: 13px;
    line-height: 1.35;
  }

  .navigation-header p,
  .structure-header span {
    color: var(--muted-foreground);
    font-size: 12px;
    line-height: 1.35;
  }

  .navigation-header p {
    max-width: 180px;
    overflow: hidden;
    text-overflow: ellipsis;
    white-space: nowrap;
  }

  .pane-status,
  .pane-placeholder {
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

  .object-list h3 {
    display: flex;
    align-items: center;
    justify-content: space-between;
    padding: 0 6px 6px;
    color: var(--muted-foreground);
    font-size: 12px;
    font-weight: 700;
  }

  .object-list h3 span {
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

  .structure-header {
    min-height: 54px;
    background: var(--background);
  }

  .structure-header div {
    display: grid;
    min-width: 0;
    gap: 2px;
  }

  .structure-header h2 {
    overflow: hidden;
    color: var(--foreground);
    font-size: 14px;
    line-height: 1.35;
    text-overflow: ellipsis;
    white-space: nowrap;
  }

  .structure-sections {
    display: grid;
    align-content: start;
    gap: 12px;
    min-width: 0;
    min-height: 0;
    overflow: auto;
    padding: 12px;
  }

  .structure-sections.document-structure {
    grid-template-rows: minmax(320px, 1fr) auto auto;
    align-content: stretch;
  }

  .metadata-section {
    min-width: 0;
    border: 1px solid var(--border);
    border-radius: var(--radius-md);
    background: var(--card);
  }

  .document-fields-section {
    display: grid;
    grid-template-rows: auto minmax(0, 1fr);
    min-height: 420px;
  }

  .document-tree-shell {
    min-width: 0;
    min-height: 0;
    overflow: hidden;
  }

  .metadata-section h3 {
    display: flex;
    align-items: center;
    justify-content: space-between;
    border-bottom: 1px solid var(--border);
    color: var(--foreground);
    font-size: 13px;
    line-height: 1.35;
    padding: 9px 10px;
  }

  .metadata-section h3 span {
    color: var(--muted-foreground);
    font-size: 12px;
    font-weight: 600;
  }

  .table-scroll {
    max-height: 300px;
    overflow: auto;
  }

  .table-scroll.compact {
    max-height: 220px;
  }

  table {
    width: 100%;
    min-width: 680px;
    border-collapse: collapse;
    font-size: 13px;
  }

  th,
  td {
    border-bottom: 1px solid var(--border);
    padding: 8px 10px;
    text-align: left;
    vertical-align: top;
  }

  th {
    position: sticky;
    top: 0;
    z-index: 1;
    background: var(--muted);
    color: var(--muted-foreground);
    font-size: 12px;
    font-weight: 700;
  }

  td {
    color: var(--foreground);
    line-height: 1.35;
  }

  tbody tr:last-child td {
    border-bottom: 0;
  }

  .badge {
    display: inline-flex;
    align-items: center;
    min-height: 22px;
    border: 1px solid var(--border);
    border-radius: var(--radius-sm);
    color: var(--muted-foreground);
    font-size: 11px;
    font-weight: 700;
    padding: 2px 6px;
  }

  .badge.primary {
    border-color: var(--primary);
    color: var(--primary);
  }

  .key-name {
    display: inline-flex;
    align-items: center;
    max-width: 220px;
    gap: 6px;
  }

  .key-name strong {
    overflow: hidden;
    text-overflow: ellipsis;
    white-space: nowrap;
  }

  .empty-block {
    color: var(--muted-foreground);
    font-size: 13px;
    padding: 12px;
  }

  @media (max-width: 760px) {
    .structure-panel {
      grid-template-columns: minmax(150px, 36%) minmax(0, 1fr);
    }

    table {
      min-width: 560px;
    }
  }
</style>
