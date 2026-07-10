<script lang="ts">
  import { onMount } from 'svelte';
  import { Database, Info, Languages, Moon, Pencil, Plus, Sun, Trash2 } from '@lucide/svelte';
  import {
    createDataSource,
    deleteDataSource,
    getAppSettings,
    listDataSources,
    testDataSourceConnection,
    type TestConnectionResult,
    updateAppSettings,
    updateDataSource
  } from '$lib/api/dataSources';
  import DataSourceForm, {
    type DataSourceFormValue
  } from '$lib/components/DataSourceForm.svelte';
  import LicenseDialog from '$lib/components/LicenseDialog.svelte';
  import ToastViewport from '$lib/components/ToastViewport.svelte';
  import Button from '$lib/components/ui/Button.svelte';
  import { formatMessage, locale, t, type Locale } from '$lib/i18n';
  import { openDataSourceTab, restoreDataSourceTabs } from '$lib/stores/dataSourceTabs';
  import { applyTheme, theme, type Theme } from '$lib/theme';

  let isDataSourceMenuOpen = false;
  let isDataSourceDialogOpen = false;
  let editingDataSource: DataSourceFormValue | null = null;
  let dataSources: DataSourceFormValue[] = [];
  let dataSourceError = '';
  let testConnectionResult: TestConnectionResult | null = null;
  let isTestConnectionDialogOpen = false;
  let isLicenseDialogOpen = false;
  let isMounted = false;
  let persistedLocale: Locale | null = null;
  let persistedTheme: Theme | null = null;

  onMount(() => {
    void initializeApp();
  });

  async function initializeApp() {
    const savedTheme = localStorage.getItem('theme') as Theme | null;
    const savedLocale = localStorage.getItem('locale') as Locale | null;
    if (savedTheme === 'dark' || savedTheme === 'light') {
      theme.set(savedTheme);
      persistedTheme = savedTheme;
    }
    if (savedLocale === 'ja' || savedLocale === 'en') {
      locale.set(savedLocale);
      persistedLocale = savedLocale;
    }
    try {
      const settings = await getAppSettings();
      if (settings.language === 'ja' || settings.language === 'en') {
        locale.set(settings.language);
        persistedLocale = settings.language;
        localStorage.setItem('locale', settings.language);
      }
      if (settings.theme === 'dark' || settings.theme === 'light') {
        theme.set(settings.theme);
        persistedTheme = settings.theme;
        localStorage.setItem('theme', settings.theme);
      }
    } catch {
      // Keep the local fallback when the backend settings file is unavailable.
    }
    isMounted = true;
    void loadDataSources();
  }

  $: if (isMounted) {
    applyTheme($theme);
    localStorage.setItem('theme', $theme);
    localStorage.setItem('locale', $locale);
    if ($locale !== persistedLocale || $theme !== persistedTheme) {
      persistedLocale = $locale;
      persistedTheme = $theme;
      void updateAppSettings({ language: $locale, theme: $theme }).catch(() => {
        // The UI can keep using localStorage if saving the shared config fails.
      });
    }
  }

  function openCreateDialog() {
    editingDataSource = null;
    isDataSourceDialogOpen = true;
    isDataSourceMenuOpen = false;
  }

  function openEditDialog(dataSource: DataSourceFormValue) {
    editingDataSource = dataSource;
    isDataSourceDialogOpen = true;
  }

  async function selectDataSource(dataSource: DataSourceFormValue) {
    await openDataSourceTab(dataSource);
    isDataSourceMenuOpen = false;
  }

  function dataSourceEndpoint(dataSource: DataSourceFormValue) {
    if (dataSource.driver === 'sqlite') {
      return dataSource.database || '-';
    }
    return `${dataSource.host}:${dataSource.port}`;
  }

  function closeDialog() {
    isDataSourceDialogOpen = false;
    editingDataSource = null;
  }

  async function loadDataSources() {
    try {
      dataSourceError = '';
      dataSources = await listDataSources();
      await restoreDataSourceTabs(dataSources);
    } catch (err) {
      dataSourceError = err instanceof Error ? err.message : 'Failed to load data sources';
    }
  }

  async function saveDataSource(value: DataSourceFormValue) {
    try {
      dataSourceError = '';
      const saved = editingDataSource
        ? await updateDataSource(value)
        : await createDataSource(value);
      const index = dataSources.findIndex((item) => item.id === saved.id);
      dataSources =
        index === -1
          ? [...dataSources, saved]
          : dataSources.map((item) => (item.id === saved.id ? saved : item));
      closeDialog();
    } catch (err) {
      dataSourceError = err instanceof Error ? err.message : 'Failed to save data source';
    }
  }

  async function removeDataSource(dataSource: DataSourceFormValue) {
    if (!confirm(formatMessage($t.deleteDataSourceConfirm, { name: dataSource.name }))) {
      return;
    }

    try {
      dataSourceError = '';
      await deleteDataSource(dataSource.id);
      dataSources = dataSources.filter((item) => item.id !== dataSource.id);
    } catch (err) {
      dataSourceError = err instanceof Error ? err.message : 'Failed to delete data source';
    }
  }

  async function checkConnection(value: DataSourceFormValue) {
    try {
      testConnectionResult = await testDataSourceConnection(value);
    } catch (err) {
      testConnectionResult = {
        ok: false,
        message: err instanceof Error ? err.message : 'Failed to test connection'
      };
    }
    isTestConnectionDialogOpen = true;
  }

  function toggleTheme() {
    theme.set($theme === 'dark' ? 'light' : 'dark');
  }

  function toggleLocale() {
    locale.set($locale === 'ja' ? 'en' : 'ja');
  }
</script>

<svelte:head>
  <title>{$t.appTitle}</title>
</svelte:head>

<main class="app-shell">
  <aside class="nav-rail" aria-label="Primary">
    <Button
      aria-expanded={isDataSourceMenuOpen}
      aria-label={$t.dataSources}
      className={`nav-button ${isDataSourceMenuOpen ? 'active' : ''}`}
      title={$t.dataSources}
      type="button"
      variant="ghost"
      size="icon"
      on:click={() => (isDataSourceMenuOpen = !isDataSourceMenuOpen)}
    >
      <Database aria-hidden="true" size={18} />
    </Button>

    <div class="nav-spacer"></div>

    <Button
      aria-label={$t.theme}
      className="nav-button"
      title={$t.theme}
      type="button"
      variant="ghost"
      size="icon"
      on:click={toggleTheme}
    >
      {#if $theme === 'dark'}
        <Sun aria-hidden="true" size={17} />
      {:else}
        <Moon aria-hidden="true" size={17} />
      {/if}
    </Button>

    <Button
      aria-label={$t.language}
      className="nav-button"
      title={$t.language}
      type="button"
      variant="ghost"
      size="icon"
      on:click={toggleLocale}
    >
      <Languages aria-hidden="true" size={17} />
    </Button>

    <Button
      aria-label={$t.licenseDialogTitle}
      className="nav-button"
      title={$t.licenseDialogTitle}
      type="button"
      variant="ghost"
      size="icon"
      on:click={() => (isLicenseDialogOpen = true)}
    >
      <Info aria-hidden="true" size={17} />
    </Button>
  </aside>

  <section class="content-space" aria-label="Content">
    <slot />

    {#if isDataSourceMenuOpen}
      <section class="data-source-menu" aria-label={$t.dataSourceMenu}>
        <div class="menu-surface">
          <header class="menu-header">
            <span>{$t.dataSources}</span>
            <Button
              aria-label={$t.addDataSource}
              className="header-add-button"
              title={$t.addDataSource}
              type="button"
              variant="ghost"
              size="icon"
              on:click={openCreateDialog}
            >
              <Plus aria-hidden="true" size={15} />
            </Button>
          </header>

          <div class="data-source-list" aria-label={$t.createdConnections}>
            {#if dataSourceError}
              <p>{dataSourceError}</p>
            {:else if dataSources.length === 0}
              <p>{$t.noConnections}</p>
            {:else}
              {#each dataSources as dataSource}
                <div class="data-source-item">
                  <button
                    class="data-source-main"
                    type="button"
                    on:click={() => selectDataSource(dataSource)}
                  >
                    <strong>{dataSource.name}</strong>
                    <span>{dataSource.driver} / {dataSourceEndpoint(dataSource)}</span>
                  </button>
                  <div class="data-source-actions" aria-label={`${dataSource.name} actions`}>
                    <button
                      aria-label={`${dataSource.name} ${$t.edit}`}
                      class="data-source-action"
                      title={$t.edit}
                      type="button"
                      on:click|stopPropagation={() => openEditDialog(dataSource)}
                    >
                      <Pencil aria-hidden="true" size={14} />
                    </button>
                    <button
                      aria-label={`${dataSource.name} ${$t.delete}`}
                      class="data-source-action destructive"
                      title={$t.delete}
                      type="button"
                      on:click|stopPropagation={() => void removeDataSource(dataSource)}
                    >
                      <Trash2 aria-hidden="true" size={14} />
                    </button>
                  </div>
                </div>
              {/each}
            {/if}
          </div>
        </div>
      </section>
    {/if}
  </section>

  {#if isDataSourceDialogOpen}
    <section class="dialog-backdrop">
      <div class="dialog" aria-label={$t.dataSourceEditDialog} role="dialog" aria-modal="true">
        <header>
          <h1>{editingDataSource ? $t.editDataSource : $t.addDataSource}</h1>
        </header>
        <DataSourceForm
          labels={{
            name: $t.name,
            driver: $t.driver,
            host: $t.host,
            port: $t.port,
            database: $t.database,
            username: $t.username,
            password: $t.password,
            testConnection: $t.testConnection,
            cancel: $t.cancel,
            databaseFile: $t.databaseFile,
            dbNumber: $t.dbNumber
          }}
          onCancel={closeDialog}
          onSubmit={saveDataSource}
          onTestConnection={checkConnection}
          submitLabel={editingDataSource ? $t.update : $t.add}
          value={editingDataSource ?? undefined}
        />
      </div>
    </section>
  {/if}

  {#if isTestConnectionDialogOpen && testConnectionResult}
    <section class="dialog-backdrop">
      <div class="result-dialog" aria-label={$t.testConnectionTitle} role="dialog" aria-modal="true">
        <header>
          <h1>{$t.testConnectionTitle}</h1>
        </header>
        <p class:success={testConnectionResult.ok} class:error={!testConnectionResult.ok}>
          {testConnectionResult.ok ? $t.testConnectionSuccess : $t.testConnectionFailure}
        </p>
        {#if !testConnectionResult.ok}
          <div class="reason">
            <strong>{$t.reason}</strong>
            <span>{testConnectionResult.message}</span>
          </div>
        {/if}
        <footer>
          <Button type="button" on:click={() => (isTestConnectionDialogOpen = false)}>
            {$t.close}
          </Button>
        </footer>
      </div>
    </section>
  {/if}

  {#if isLicenseDialogOpen}
    <LicenseDialog onClose={() => (isLicenseDialogOpen = false)} />
  {/if}
</main>

<ToastViewport />

<style>
  :global(html),
  :global(body) {
    width: 100%;
    height: 100%;
    margin: 0;
    overflow: hidden;
  }

  :global(html) {
    --background: #ffffff;
    --foreground: #17202a;
    --card: #ffffff;
    --card-foreground: #17202a;
    --popover: #ffffff;
    --popover-foreground: #17202a;
    --primary: #245f7a;
    --primary-hover: #1f5269;
    --primary-foreground: #ffffff;
    --muted: #f4f6f8;
    --muted-foreground: #63727e;
    --accent: #e9eef2;
    --accent-foreground: #17202a;
    --border: #d1dbe3;
    --ring: #2b6f8f;
    --ring-soft: rgba(43, 111, 143, 0.14);
    --shadow-popover: 0 18px 48px rgba(15, 23, 32, 0.18);
    --shadow-dialog: 0 24px 64px rgba(15, 23, 32, 0.24);
    --overlay: rgba(15, 23, 32, 0.32);
    --radius-sm: 6px;
    --radius-md: 8px;
  }

  :global(html.dark) {
    --background: #0f141a;
    --foreground: #e6edf3;
    --card: #141b22;
    --card-foreground: #e6edf3;
    --popover: #141b22;
    --popover-foreground: #e6edf3;
    --primary: #4b9fbd;
    --primary-hover: #5dadc9;
    --primary-foreground: #081016;
    --muted: #0b1117;
    --muted-foreground: #9aa8b4;
    --accent: #202a34;
    --accent-foreground: #f5f8fb;
    --border: #283642;
    --ring: #62b5d2;
    --ring-soft: rgba(98, 181, 210, 0.18);
    --shadow-popover: 0 18px 48px rgba(0, 0, 0, 0.34);
    --shadow-dialog: 0 24px 64px rgba(0, 0, 0, 0.44);
    --overlay: rgba(0, 0, 0, 0.5);
  }

  :global(body) {
    font-family:
      Inter, ui-sans-serif, system-ui, -apple-system, BlinkMacSystemFont, "Segoe UI", sans-serif;
    color: var(--foreground);
    background: var(--muted);
  }

  :global(*) {
    box-sizing: border-box;
  }

  .app-shell {
    position: relative;
    display: grid;
    grid-template-columns: 48px minmax(0, 1fr);
    width: 100vw;
    height: 100dvh;
    overflow: hidden;
  }

  .nav-rail {
    display: grid;
    grid-auto-rows: 32px;
    align-content: start;
    justify-items: center;
    gap: 8px;
    width: 48px;
    height: 100%;
    padding: 8px 0;
    overflow: hidden;
    border-right: 1px solid var(--border);
    background: var(--card);
  }

  .nav-spacer {
    min-height: 0;
  }

  :global(.nav-button.active) {
    background: var(--accent);
    color: var(--accent-foreground);
  }

  .nav-rail {
    grid-template-rows: 32px minmax(0, 1fr) 32px 32px 32px;
  }

  .content-space {
    position: relative;
    min-width: 0;
    min-height: 0;
    overflow: hidden;
    background: var(--muted);
  }

  .data-source-menu {
    position: absolute;
    top: 6px;
    left: 8px;
    z-index: 10;
    width: 304px;
    max-height: calc(100dvh - 16px);
    overflow: visible;
    color: var(--popover-foreground);
  }

  .menu-surface {
    position: relative;
    z-index: 2;
    overflow: hidden;
    border: 1px solid var(--border);
    border-radius: 10px;
    background: var(--popover);
    box-shadow: var(--shadow-popover);
  }

  .menu-header {
    display: flex;
    align-items: center;
    justify-content: space-between;
    gap: 12px;
    height: 36px;
    padding: 0 12px;
    border-bottom: 1px solid var(--border);
    background: color-mix(in srgb, var(--popover) 92%, var(--accent));
  }

  .menu-header span {
    color: var(--foreground);
    font-size: 15px;
    font-weight: 800;
    letter-spacing: 0;
  }

  :global(.header-add-button) {
    flex: 0 0 auto;
    width: 26px;
    height: 26px;
    border-radius: 999px !important;
  }

  :global(.header-add-button:hover),
  .data-source-main:hover,
  .data-source-item:focus-within .data-source-main,
  .data-source-item:hover .data-source-main {
    background: var(--accent);
    color: var(--accent-foreground);
  }

  .data-source-list {
    display: grid;
    max-height: calc(100dvh - 52px);
    overflow: hidden;
    padding: 8px 6px;
  }

  .data-source-list p {
    margin: 0;
    padding: 12px 10px 14px;
    color: var(--muted-foreground);
    font-size: 13px;
  }

  .data-source-item {
    position: relative;
    min-width: 0;
    overflow: hidden;
    border-radius: var(--radius-sm);
  }

  .data-source-main {
    display: grid;
    gap: 3px;
    width: 100%;
    min-width: 0;
    border: 0;
    border-radius: var(--radius-sm);
    background: var(--popover);
    color: var(--popover-foreground);
    cursor: pointer;
    font: inherit;
    padding: 9px 72px 9px 10px;
    text-align: left;
  }

  .data-source-actions {
    position: absolute;
    top: 50%;
    right: 7px;
    display: flex;
    align-items: center;
    gap: 6px;
    opacity: 0;
    pointer-events: none;
    transform: translate(42px, -50%);
    transition:
      opacity 140ms ease,
      transform 160ms ease;
  }

  .data-source-item:hover .data-source-actions,
  .data-source-item:focus-within .data-source-actions {
    opacity: 1;
    pointer-events: auto;
    transform: translate(0, -50%);
  }

  .data-source-action {
    display: inline-grid;
    place-items: center;
    width: 28px;
    height: 28px;
    border: 1px solid var(--border);
    border-radius: 999px;
    background: var(--card);
    color: var(--foreground);
    cursor: pointer;
    padding: 0;
    box-shadow: 0 6px 18px rgba(15, 23, 32, 0.14);
  }

  .data-source-action:hover,
  .data-source-action:focus-visible {
    border-color: var(--ring);
    background: var(--primary);
    color: var(--primary-foreground);
    outline: none;
  }

  .data-source-action.destructive:hover,
  .data-source-action.destructive:focus-visible {
    border-color: #b42318;
    background: #b42318;
    color: #ffffff;
  }

  .data-source-list strong,
  .data-source-list span {
    min-width: 0;
    overflow: hidden;
    text-overflow: ellipsis;
    white-space: nowrap;
  }

  .data-source-list strong {
    font-size: 13px;
  }

  .data-source-list span {
    color: var(--muted-foreground);
    font-size: 12px;
  }

  .dialog-backdrop {
    position: fixed;
    inset: 0;
    z-index: 20;
    display: grid;
    place-items: center;
    background: var(--overlay);
  }

  .dialog {
    width: min(560px, calc(100vw - 48px));
    border: 1px solid var(--border);
    border-radius: var(--radius-md);
    background: var(--card);
    color: var(--card-foreground);
    box-shadow: var(--shadow-dialog);
    padding: 18px;
  }

  .dialog header {
    margin-bottom: 16px;
  }

  .result-dialog {
    display: grid;
    gap: 14px;
    width: min(420px, calc(100vw - 48px));
    border: 1px solid var(--border);
    border-radius: var(--radius-md);
    background: var(--card);
    color: var(--card-foreground);
    box-shadow: var(--shadow-dialog);
    padding: 18px;
  }

  .result-dialog p {
    margin: 0;
    font-size: 14px;
    font-weight: 700;
  }

  .result-dialog .success {
    color: #16804c;
  }

  .result-dialog .error {
    color: #b42318;
  }

  .reason {
    display: grid;
    gap: 6px;
    min-width: 0;
    padding: 10px;
    border: 1px solid var(--border);
    border-radius: var(--radius-sm);
    background: var(--muted);
  }

  .reason strong {
    font-size: 12px;
  }

  .reason span {
    overflow-wrap: anywhere;
    color: var(--muted-foreground);
    font-size: 12px;
    line-height: 1.5;
  }

  .result-dialog footer {
    display: flex;
    justify-content: flex-end;
  }

  h1 {
    margin: 0;
    font-size: 18px;
    line-height: 1.35;
  }
</style>
