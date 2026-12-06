<script lang="ts">
  import { BANNER_ACTION, BANNER_ACTION_LABEL, type BannerAction } from "../services/updateBanner";
  import { updateState } from "../stores/update.svelte";

  const PRIMARY_ACTIONS: BannerAction[] = [BANNER_ACTION.update, BANNER_ACTION.restart, BANNER_ACTION.tryAgain];
</script>

{#if updateState.banner}
  <div class="update-banner" role="status">
    <span class="update-banner-text">{updateState.banner.text}</span>
    {#each updateState.banner.actions as action (action)}
      <button
        type="button"
        class:primary={PRIMARY_ACTIONS.includes(action)}
        onclick={() => updateState.act(action)}
      >
        {BANNER_ACTION_LABEL[action]}
      </button>
    {/each}
  </div>
{/if}

<style>
  .update-banner {
    display: flex;
    align-items: center;
    justify-content: center;
    gap: 0.75rem;
    padding: 0.5rem 1.5rem;
    background: var(--bg-surface);
    border-bottom: 1px solid var(--border-gold);
    color: var(--gold-200);
    font-size: 0.85rem;
  }

  button {
    padding: 0.3rem 0.9rem;
    background: transparent;
    color: var(--text-gold);
    border: 1px solid var(--border-gold);
    border-radius: var(--radius-sm);
    cursor: pointer;
    font-family: var(--font-body);
    font-size: 0.8rem;
    white-space: nowrap;
    flex-shrink: 0;
    transition: background var(--transition-fast), opacity var(--transition-fast);
  }

  button:hover {
    background: var(--bg-card-hover);
  }

  button.primary {
    background: var(--gold-400);
    color: var(--bg-deep);
    border-color: var(--gold-400);
    font-weight: 500;
  }

  button.primary:hover {
    background: var(--gold-300);
  }
</style>
