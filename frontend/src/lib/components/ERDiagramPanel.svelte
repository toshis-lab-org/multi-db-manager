<script lang="ts">
  import { RefreshCw } from '@lucide/svelte';
  import ELK, { type ElkNode } from 'elkjs/lib/elk.bundled';
  import {
    Background,
    BackgroundVariant,
    Controls,
    MarkerType,
    MiniMap,
    Position,
    SvelteFlow,
    type Edge,
    type Node
  } from '@xyflow/svelte';
  import '@xyflow/svelte/dist/style.css';
  import {
    getObjectStructure,
    listDataObjects,
    type DataObject,
    type ObjectStructure
  } from '$lib/api/dataSources';
  import type { DataSourceFormValue } from '$lib/components/DataSourceForm.svelte';
  import ERTableNode from '$lib/components/ERTableNode.svelte';
  import type { ERTableNodeData } from '$lib/components/ERTableNode.svelte';
  import Button from '$lib/components/ui/Button.svelte';
  import { formatMessage, t } from '$lib/i18n';

  export let dataSource: DataSourceFormValue;

  type ERNode = Node<ERTableNodeData, 'erTable'>;
  type EREdge = Edge<{ columns: string[]; referencedColumns: string[] }, 'smoothstep'>;

  const elk = new ELK();
  const nodeTypes = {
    erTable: ERTableNode
  };

  let loadSequence = 0;
  let loadedDataSourceID = '';
  let isLoading = false;
  let errorMessage = '';
  let skippedCount = 0;
  let nodes: ERNode[] = [];
  let edges: EREdge[] = [];

  $: isSupported = ['mysql', 'postgresql', 'sqlite'].includes(dataSource.driver);
  $: if (dataSource?.id && dataSource.id !== loadedDataSourceID) {
    loadedDataSourceID = dataSource.id;
    void loadDiagram();
  }

  async function loadDiagram() {
    const sequence = ++loadSequence;
    isLoading = true;
    errorMessage = '';
    skippedCount = 0;
    nodes = [];
    edges = [];

    if (!isSupported) {
      isLoading = false;
      return;
    }

    try {
      const objects = (await listDataObjects(dataSource.id)).filter(
        (item) => objectKind(item) === 'table'
      );
      const results = await Promise.allSettled(
        objects.map((object) => getObjectStructure(dataSource.id, object))
      );

      if (sequence !== loadSequence) {
        return;
      }

      const structures = results
        .filter((result): result is PromiseFulfilledResult<ObjectStructure> => result.status === 'fulfilled')
        .map((result) => result.value);
      skippedCount = results.length - structures.length;
      const diagram = await buildDiagram(structures);

      if (sequence !== loadSequence) {
        return;
      }

      nodes = diagram.nodes;
      edges = diagram.edges;
      if (structures.length === 0 && objects.length > 0) {
        errorMessage = $t.erStructureLoadFailed;
      }
    } catch (err) {
      if (sequence !== loadSequence) {
        return;
      }
      errorMessage = err instanceof Error ? err.message : $t.erLoadFailed;
    } finally {
      if (sequence === loadSequence) {
        isLoading = false;
      }
    }
  }

  async function buildDiagram(structures: ObjectStructure[]) {
    const diagramNodes = structures.map(toNode);
    const objectIDs = new Map(structures.map((structure) => [objectID(structure.object), structure.object]));
    const diagramEdges = buildEdges(structures, objectIDs);
    const layoutedNodes = await layoutNodes(diagramNodes, diagramEdges);

    return {
      nodes: layoutedNodes,
      edges: diagramEdges
    };
  }

  function toNode(structure: ObjectStructure): ERNode {
    const primaryColumns = new Set(
      structure.indexes.filter((index) => index.primary).flatMap((index) => index.columns)
    );
    for (const key of structure.keys) {
      if (key.type.toLowerCase().includes('primary')) {
        for (const column of key.columns) {
          primaryColumns.add(column);
        }
      }
    }
    const foreignColumns = new Set(
      structure.keys
        .filter((key) => Boolean(key.referencedObject))
        .flatMap((key) => key.columns)
    );

    return {
      id: objectID(structure.object),
      type: 'erTable',
      data: {
        title: objectLabel(structure.object),
        namespace: objectNamespace(structure.object),
        columns: structure.columns.map((column) => ({
          name: column.name || column.displayName || column.path,
          databaseType: column.databaseType || column.dataType,
          isPrimary: primaryColumns.has(column.name),
          isForeign: foreignColumns.has(column.name)
        }))
      },
      position: { x: 0, y: 0 },
      sourcePosition: Position.Right,
      targetPosition: Position.Left
    };
  }

  function buildEdges(
    structures: ObjectStructure[],
    objectIDs: Map<string, DataObject>
  ): EREdge[] {
    const result: EREdge[] = [];
    for (const structure of structures) {
      for (const key of structure.keys) {
        if (!key.referencedObject) {
          continue;
        }
        const sourceID = objectID(structure.object);
        const targetID = resolveReferencedObjectID(key, structure.object, objectIDs);
        if (!targetID || sourceID === targetID) {
          continue;
        }
        result.push({
          id: `${sourceID}:${key.name}:${targetID}`,
          type: 'smoothstep',
          source: sourceID,
          target: targetID,
          label: relationLabel(key),
          markerEnd: { type: MarkerType.ArrowClosed },
          data: {
            columns: key.columns,
            referencedColumns: key.referencedColumns
          }
        });
      }
    }
    return result;
  }

  function resolveReferencedObjectID(
    key: ObjectStructure['keys'][number],
    sourceObject: DataObject,
    objectIDs: Map<string, DataObject>
  ) {
    const referencedSchema = key.referencedSchema || objectNamespace(sourceObject);
    const exactID = makeObjectID(referencedSchema, key.referencedObject);
    if (objectIDs.has(exactID)) {
      return exactID;
    }

    const sameNamespaceID = makeObjectID(objectNamespace(sourceObject), key.referencedObject);
    if (objectIDs.has(sameNamespaceID)) {
      return sameNamespaceID;
    }

    const matches = Array.from(objectIDs.keys()).filter((id) => id.endsWith(`::${key.referencedObject}`));
    return matches.length === 1 ? matches[0] : '';
  }

  function relationLabel(key: ObjectStructure['keys'][number]) {
    const columns = key.columns.join(', ');
    const referencedColumns = key.referencedColumns.join(', ');
    return referencedColumns ? `${columns} -> ${referencedColumns}` : columns;
  }

  async function layoutNodes(diagramNodes: ERNode[], diagramEdges: EREdge[]) {
    const graph: ElkNode = {
      id: 'root',
      layoutOptions: {
        'elk.algorithm': 'layered',
        'elk.direction': 'RIGHT',
        'elk.spacing.nodeNode': '72',
        'elk.layered.spacing.nodeNodeBetweenLayers': '120',
        'elk.layered.nodePlacement.strategy': 'NETWORK_SIMPLEX'
      },
      children: diagramNodes.map((node) => ({
        id: node.id,
        width: 280,
        height: Math.min(340, Math.max(120, 42 + node.data.columns.length * 29))
      })),
      edges: diagramEdges.map((edge) => ({
        id: edge.id,
        sources: [edge.source],
        targets: [edge.target]
      }))
    };
    const layout = await elk.layout(graph);
    const positionByID = new Map(
      (layout.children ?? []).map((child) => [child.id, { x: child.x ?? 0, y: child.y ?? 0 }])
    );

    return diagramNodes.map((node) => ({
      ...node,
      position: positionByID.get(node.id) ?? node.position
    }));
  }

  function objectID(item: DataObject) {
    return makeObjectID(objectNamespace(item), item.name);
  }

  function makeObjectID(namespace: string, name: string) {
    return `${namespace}::${name}`;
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
</script>

<section class="er-panel">
  <header class="er-toolbar">
    <div>
      <h2>{$t.erDiagram}</h2>
      <p>{dataSource.database || dataSource.name}</p>
    </div>
    <Button
      aria-label={$t.reloadERDiagram}
      className="refresh-button"
      size="icon"
      type="button"
      variant="ghost"
      on:click={() => void loadDiagram()}
    >
      <RefreshCw aria-hidden="true" size={15} />
    </Button>
  </header>

  <div class="er-content">
    {#if !isSupported}
      <div class="empty-state">{$t.erUnsupported}</div>
    {:else if isLoading}
      <div class="empty-state">{$t.loading}</div>
    {:else if errorMessage}
      <div class="empty-state error">{errorMessage}</div>
    {:else if nodes.length === 0}
      <div class="empty-state">{$t.noTablesToDisplay}</div>
    {:else}
      {#if skippedCount > 0}
        <div class="notice">{formatMessage($t.erSkipped, { count: skippedCount })}</div>
      {/if}
      <SvelteFlow
        {nodes}
        {edges}
        {nodeTypes}
        fitView
        minZoom={0.2}
        maxZoom={1.6}
        nodesDraggable
        panOnScroll
      >
        <Controls />
        <MiniMap />
        <Background variant={BackgroundVariant.Dots} />
      </SvelteFlow>
    {/if}
  </div>
</section>

<style>
  .er-panel {
    display: grid;
    grid-template-rows: auto minmax(0, 1fr);
    width: 100%;
    height: 100%;
    min-width: 0;
    min-height: 0;
    overflow: hidden;
    background: var(--background);
  }

  .er-toolbar {
    display: flex;
    align-items: center;
    justify-content: space-between;
    gap: 12px;
    border-bottom: 1px solid var(--border);
    padding: 12px 14px;
  }

  .er-toolbar h2 {
    margin: 0;
    font-size: 14px;
  }

  .er-toolbar p {
    margin: 3px 0 0;
    color: var(--muted-foreground);
    font-size: 12px;
  }

  .er-content {
    position: relative;
    min-width: 0;
    min-height: 0;
    overflow: hidden;
  }

  .empty-state {
    display: grid;
    height: 100%;
    place-items: center;
    color: var(--muted-foreground);
    font-size: 13px;
  }

  .empty-state.error {
    color: var(--destructive);
  }

  .notice {
    position: absolute;
    z-index: 5;
    top: 10px;
    left: 50%;
    transform: translateX(-50%);
    border: 1px solid var(--border);
    border-radius: var(--radius-sm);
    background: var(--background);
    box-shadow: 0 8px 20px rgb(15 23 42 / 10%);
    color: var(--muted-foreground);
    font-size: 12px;
    padding: 7px 10px;
  }

  :global(.svelte-flow) {
    --xy-background-color: color-mix(in srgb, var(--muted) 30%, var(--background));
    --xy-controls-button-background-color: var(--background);
    --xy-controls-button-background-color-hover: var(--accent);
    --xy-controls-button-border-color: var(--border);
    --xy-controls-button-color: var(--foreground);
    --xy-controls-button-color-hover: var(--accent-foreground);
    --xy-controls-box-shadow: 0 8px 20px rgb(0 0 0 / 18%);
    --xy-edge-label-background-color: var(--background);
    --xy-edge-label-color: var(--foreground);
    width: 100%;
    height: 100%;
    background: color-mix(in srgb, var(--muted) 30%, var(--background));
  }

  :global(.svelte-flow__edge-text) {
    font-size: 11px;
    fill: var(--muted-foreground);
  }

  :global(.svelte-flow__edge-label) {
    border: 1px solid var(--border);
    border-radius: 4px;
    background: var(--background);
    color: var(--foreground);
    font-size: 11px;
    line-height: 1.2;
    padding: 3px 6px;
  }

  :global(.svelte-flow__edge-path) {
    stroke: var(--primary);
    stroke-width: 1.6;
  }

  :global(.svelte-flow__controls) {
    overflow: hidden;
    border: 1px solid var(--border);
    border-radius: var(--radius-sm);
    background: var(--background);
  }

  :global(.svelte-flow__controls-button) {
    background: var(--background);
    color: var(--foreground);
  }

  :global(.svelte-flow__controls-button:hover) {
    background: var(--accent);
    color: var(--accent-foreground);
  }

  :global(.svelte-flow__controls-button svg) {
    fill: currentColor;
  }
</style>
