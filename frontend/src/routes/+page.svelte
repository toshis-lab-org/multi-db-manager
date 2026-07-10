<script lang="ts">
  import { X } from '@lucide/svelte';
  import ConsolePanel from '$lib/components/ConsolePanel.svelte';
  import DataPanel from '$lib/components/DataPanel.svelte';
  import ERDiagramPanel from '$lib/components/ERDiagramPanel.svelte';
  import StructurePanel from '$lib/components/StructurePanel.svelte';
  import SummaryPanel from '$lib/components/SummaryPanel.svelte';
  import { t } from '$lib/i18n';
  import Button from '$lib/components/ui/Button.svelte';
  import {
    Tabs,
    TabsContent,
    TabsList,
    TabsTrigger
  } from '$lib/components/ui/tabs';
  import {
    activeDataSourceTabID,
    activeDataSourceInnerTabs,
    closeDataSourceTab,
    dataSourceTabs,
    selectDataSourceInnerTab,
    selectDataSourceTab
  } from '$lib/stores/dataSourceTabs';

  $: baseInnerTabs = [
    { id: 'summary', label: $t.summary },
    { id: 'console', label: $t.console },
    { id: 'data', label: $t.data },
    { id: 'structure', label: $t.structure }
  ];
  $: erInnerTab = { id: 'er', label: $t.erDiagram };
  const defaultInnerTabID = 'summary';

  function innerTabsFor(dataSource: (typeof $dataSourceTabs)[number]['dataSource']) {
    return supportsERDiagram(dataSource.driver) ? [...baseInnerTabs, erInnerTab] : baseInnerTabs;
  }

  function activeInnerTabValue(tab: (typeof $dataSourceTabs)[number]) {
    const currentValue = $activeDataSourceInnerTabs[tab.id] ?? defaultInnerTabID;
    const validIDs = new Set(innerTabsFor(tab.dataSource).map((innerTab) => innerTab.id));
    return validIDs.has(currentValue) ? currentValue : defaultInnerTabID;
  }

  function supportsERDiagram(driver: string) {
    return driver === 'mysql' || driver === 'postgresql' || driver === 'sqlite';
  }
</script>

<section class="page-content" aria-label="Page content">
  {#if $dataSourceTabs.length > 0}
    <Tabs
      value={$activeDataSourceTabID ?? undefined}
      onValueChange={(value) => void selectDataSourceTab(value)}
      className="data-source-tabs"
    >
      <TabsList aria-label="Data source tabs">
        {#each $dataSourceTabs as tab}
          <div>
            <TabsTrigger value={tab.id}>
              <span>{tab.dataSource.name}</span>
            </TabsTrigger>
            <Button
              aria-label="Close tab"
              size="icon"
              type="button"
              variant="ghost"
              on:click={() => void closeDataSourceTab(tab.id)}
            >
              <X aria-hidden="true" size={13} />
            </Button>
          </div>
        {/each}
      </TabsList>

      {#each $dataSourceTabs as tab}
        <TabsContent value={tab.id}>
          <Tabs
            value={activeInnerTabValue(tab)}
            onValueChange={(value) => void selectDataSourceInnerTab(tab.id, value)}
            className="workspace-tabs"
          >
            <TabsList aria-label={`${tab.dataSource.name} workspace tabs`}>
              {#each innerTabsFor(tab.dataSource) as innerTab}
                <TabsTrigger value={innerTab.id}>{innerTab.label}</TabsTrigger>
              {/each}
            </TabsList>

            <TabsContent value="summary">
              <SummaryPanel dataSource={tab.dataSource} />
            </TabsContent>

            <TabsContent value="console">
              <ConsolePanel dataSource={tab.dataSource} initialQueryText={tab.queryText} tabID={tab.id} />
            </TabsContent>

            <TabsContent value="data">
              <DataPanel dataSource={tab.dataSource} />
            </TabsContent>

            <TabsContent value="structure">
              <StructurePanel dataSource={tab.dataSource} />
            </TabsContent>

            {#if supportsERDiagram(tab.dataSource.driver)}
              <TabsContent value="er">
                <ERDiagramPanel dataSource={tab.dataSource} />
              </TabsContent>
            {/if}
          </Tabs>
        </TabsContent>
      {/each}
    </Tabs>
  {/if}
</section>

<style>
  .page-content {
    width: 100%;
    height: 100%;
    min-width: 0;
    min-height: 0;
    overflow: hidden;
  }

  :global(.workspace-tabs .tabs-trigger) {
    justify-content: center;
    padding-right: 12px;
    text-align: center;
  }
</style>
