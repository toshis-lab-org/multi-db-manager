<script lang="ts">
  import { ExternalLink, X } from '@lucide/svelte';
  import Button from '$lib/components/ui/Button.svelte';
  import { t } from '$lib/i18n';
  import packageInfo from '../../../package.json';

  export let onClose: () => void;
</script>

<section class="dialog-backdrop">
  <div class="license-dialog" aria-label={$t.licenseDialogTitle} role="dialog" aria-modal="true">
    <header>
      <div>
        <p>{$t.licenseDialogEyebrow}</p>
        <h1>{$t.licenseDialogTitle}</h1>
      </div>
      <Button
        aria-label={$t.close}
        className="license-close-button"
        title={$t.close}
        type="button"
        variant="ghost"
        size="icon"
        on:click={onClose}
      >
        <X aria-hidden="true" size={16} />
      </Button>
    </header>

    <div class="license-content">
      <section class="license-section">
        <h2>Multi DB Manager</h2>
        <dl>
          <div>
            <dt>{$t.version}</dt>
            <dd>{packageInfo.version}</dd>
          </div>
          <div>
            <dt>{$t.projectLicense}</dt>
            <dd>{$t.projectLicenseDescription}</dd>
          </div>
        </dl>
      </section>

      <section class="license-section">
        <h2>{$t.thirdPartyLicenses}</h2>
        <p>{$t.thirdPartyLicenseDescription}</p>
      </section>

      <section class="license-section">
        <h2>{$t.licenseFiles}</h2>
        <p>{$t.licenseFilesDescription}</p>
        <div class="license-links">
          <a
            class="repository-link"
            href="/licenses/third-party-licenses.txt"
            target="_blank"
          >
            <span>{$t.bundledLicenseFile}</span>
            <ExternalLink aria-hidden="true" size={14} />
          </a>
        </div>
      </section>
    </div>

    <footer>
      <Button type="button" on:click={onClose}>{$t.close}</Button>
    </footer>
  </div>
</section>

<style>
  .dialog-backdrop {
    position: fixed;
    inset: 0;
    z-index: 20;
    display: grid;
    place-items: center;
    background: var(--overlay);
  }

  .license-dialog {
    display: grid;
    grid-template-rows: auto minmax(0, 1fr) auto;
    gap: 14px;
    width: min(680px, calc(100vw - 48px));
    max-height: min(760px, calc(100dvh - 48px));
    border: 1px solid var(--border);
    border-radius: var(--radius-md);
    background: var(--card);
    color: var(--card-foreground);
    box-shadow: var(--shadow-dialog);
    padding: 18px;
  }

  header {
    display: flex;
    align-items: start;
    justify-content: space-between;
    gap: 16px;
  }

  header p {
    margin: 0 0 4px;
    color: var(--muted-foreground);
    font-size: 12px;
    font-weight: 700;
  }

  h1,
  h2,
  p {
    margin: 0;
  }

  h1 {
    font-size: 18px;
    line-height: 1.35;
  }

  h2 {
    font-size: 13px;
    line-height: 1.35;
  }

  :global(.license-close-button) {
    flex: 0 0 auto;
  }

  .license-content {
    display: grid;
    gap: 12px;
    min-height: 0;
    overflow: auto;
    padding-right: 4px;
  }

  .license-section {
    display: grid;
    gap: 10px;
    min-width: 0;
    border: 1px solid var(--border);
    border-radius: var(--radius-sm);
    background: var(--muted);
    padding: 12px;
  }

  dl {
    display: grid;
    gap: 8px;
    margin: 0;
  }

  dl div {
    display: grid;
    grid-template-columns: 120px minmax(0, 1fr);
    gap: 12px;
  }

  dt {
    color: var(--muted-foreground);
    font-size: 12px;
    font-weight: 700;
  }

  dd {
    margin: 0;
    min-width: 0;
    overflow-wrap: anywhere;
    font-size: 13px;
    line-height: 1.5;
  }

  .license-section p {
    color: var(--muted-foreground);
    font-size: 13px;
    line-height: 1.55;
  }

  .license-links {
    display: flex;
    flex-wrap: wrap;
    gap: 8px;
  }

  .repository-link {
    display: inline-flex;
    align-items: center;
    justify-content: center;
    gap: 7px;
    min-height: 32px;
    border: 1px solid var(--border);
    border-radius: var(--radius-sm);
    background: var(--card);
    color: var(--foreground);
    font-size: 13px;
    font-weight: 700;
    padding: 0 10px;
    text-decoration: none;
  }

  .repository-link:hover {
    border-color: var(--ring);
    background: var(--accent);
  }

  footer {
    display: flex;
    justify-content: flex-end;
  }

  @media (max-width: 560px) {
    .license-dialog {
      width: calc(100vw - 24px);
      max-height: calc(100dvh - 24px);
      padding: 14px;
    }

    dl div {
      grid-template-columns: minmax(0, 1fr);
      gap: 4px;
    }
  }
</style>
