<script lang="ts">
  import { X } from '@lucide/svelte';
  import { t } from '$lib/i18n';
  import { dismissToast, toasts } from '$lib/stores/toasts';
</script>

<div class="toast-viewport" aria-live="polite" aria-label={$t.toastNotifications}>
  {#each $toasts as toastItem (toastItem.id)}
    <section class={`toast toast-${toastItem.kind}`}>
      <p>{toastItem.message}</p>
      <button
        aria-label={$t.closeNotification}
        type="button"
        on:click={() => dismissToast(toastItem.id)}
      >
        <X aria-hidden="true" size={14} />
      </button>
    </section>
  {/each}
</div>

<style>
  .toast-viewport {
    position: fixed;
    z-index: 100;
    top: 14px;
    right: 14px;
    display: grid;
    width: min(360px, calc(100vw - 28px));
    gap: 8px;
    pointer-events: none;
  }

  .toast {
    display: grid;
    grid-template-columns: minmax(0, 1fr) 28px;
    align-items: start;
    gap: 8px;
    border: 1px solid var(--border);
    border-left-width: 4px;
    border-radius: var(--radius-sm);
    background: var(--background);
    box-shadow: 0 14px 34px rgb(0 0 0 / 18%);
    color: var(--foreground);
    padding: 10px 8px 10px 12px;
    pointer-events: auto;
  }

  .toast-info {
    border-left-color: var(--primary);
  }

  .toast-success {
    border-left-color: #16a34a;
  }

  .toast-warning {
    border-left-color: #d97706;
  }

  .toast-error {
    border-left-color: var(--destructive);
  }

  p {
    margin: 0;
    font-size: 13px;
    line-height: 1.45;
  }

  button {
    display: inline-flex;
    align-items: center;
    justify-content: center;
    width: 26px;
    height: 26px;
    border: 0;
    border-radius: var(--radius-sm);
    background: transparent;
    color: var(--muted-foreground);
    cursor: pointer;
  }

  button:hover {
    background: var(--accent);
    color: var(--accent-foreground);
  }
</style>
