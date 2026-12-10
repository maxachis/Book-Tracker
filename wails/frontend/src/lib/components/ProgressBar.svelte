<script lang="ts">
  interface Props {
    percentage: number;
    showLabel?: boolean;
    /** Light up the slice just added (or show the slice just removed) when the bar changes. */
    glowOnChange?: boolean;
    /**
     * Where today began, as a percentage. When given, progress before it is
     * drawn dim and today's stretch bright, so the day's reading stands out.
     */
    dayStartPercentage?: number;
  }

  let { percentage, showLabel = true, glowOnChange = false, dayStartPercentage }: Props = $props();

  /** How long a highlight lasts; changes within it extend the same highlight. */
  const GLOW_MS = 900;
  /** So a tiny step (one page of a long book) still shows a visible sliver. */
  const MIN_GLOW_WIDTH_PCT = 0.6;

  const clampedPercentage = $derived(Math.min(100, Math.max(0, percentage)));
  const isComplete = $derived(clampedPercentage >= 100);
  /** Today's stretch, or null when the bar isn't split (or is complete, which stays all green). */
  const todaySegment = $derived.by(() => {
    if (dayStartPercentage === undefined || isComplete) return null;
    const from = Math.min(clampedPercentage, Math.max(0, dayStartPercentage));
    return { from, width: clampedPercentage - from };
  });

  // svelte-ignore state_referenced_locally
  let previous = clampedPercentage;
  let glow = $state<{ from: number; to: number; key: number } | null>(null);
  let glowTimer: ReturnType<typeof setTimeout> | undefined;

  // The highlight spans from where the burst of changes began to where the
  // bar is now: added ground glows bright, removed ground shows as a fading ghost.
  $effect.pre(() => {
    const current = clampedPercentage;
    const changed = current !== previous;
    const from = glow?.from ?? previous;
    previous = current;
    if (!glowOnChange || !changed) return;
    clearTimeout(glowTimer);
    if (current === from) {
      glow = null;
      return;
    }
    glow = { from, to: current, key: (glow?.key ?? 0) + 1 };
    glowTimer = setTimeout(() => (glow = null), GLOW_MS);
  });

  $effect(() => () => clearTimeout(glowTimer));
</script>

<div class="progress-bar-container">
  <div class="progress-bar">
    <div
      class="progress-fill"
      class:complete={isComplete}
      class:before-today={!!todaySegment}
      style="width: {clampedPercentage}%"
    >
      <div class="progress-shine"></div>
    </div>
    {#if todaySegment}
      <div
        class="progress-today"
        class:from-start={todaySegment.from <= 0}
        style:left="{todaySegment.from}%"
        style:width="{todaySegment.width}%"
      >
        <div class="progress-shine"></div>
      </div>
    {/if}
    {#if glow}
      {#key glow.key}
        <div
          class="progress-glow"
          class:removed={glow.to < glow.from}
          style:left="{Math.min(glow.from, glow.to)}%"
          style:width="{Math.max(MIN_GLOW_WIDTH_PCT, Math.abs(glow.to - glow.from))}%"
        ></div>
      {/key}
    {/if}
  </div>
  {#if showLabel}
    <span class="progress-label" class:complete={isComplete}>
      {Math.round(clampedPercentage)}%
    </span>
  {/if}
</div>

<style>
  .progress-bar-container {
    display: flex;
    align-items: center;
    gap: 0.6rem;
  }

  .progress-bar {
    flex: 1;
    height: 6px;
    background: rgba(212, 185, 120, 0.08);
    border-radius: 3px;
    position: relative;
  }

  .progress-fill {
    height: 100%;
    background: linear-gradient(90deg, var(--gold-600), var(--gold-400));
    border-radius: 3px;
    transition: width 0.4s cubic-bezier(0.4, 0, 0.2, 1);
    position: relative;
    overflow: hidden;
  }

  /* Split bar: reading before today sinks to bronze, today's pages brighten toward cream. */
  .progress-fill.before-today {
    background: linear-gradient(90deg, #5a4720, #7d6429);
  }

  .progress-today {
    position: absolute;
    top: 0;
    bottom: 0;
    background: linear-gradient(90deg, var(--gold-400), var(--gold-100));
    border-radius: 0 3px 3px 0;
    overflow: hidden;
    pointer-events: none;
    transition:
      left 0.4s cubic-bezier(0.4, 0, 0.2, 1),
      width 0.4s cubic-bezier(0.4, 0, 0.2, 1);
  }

  .progress-today.from-start {
    border-radius: 3px;
  }

  /* The slice a press just added glows, then settles into the bar. */
  .progress-glow {
    position: absolute;
    top: -2px;
    bottom: -2px;
    border-radius: 3px;
    background: rgba(240, 215, 140, 0.9);
    box-shadow: 0 0 10px 2px rgba(240, 215, 140, 0.9);
    pointer-events: none;
    animation: glow-fade 900ms ease-out forwards;
  }

  /* The slice a press just took back: a dim ghost of what was there. */
  .progress-glow.removed {
    background: rgba(212, 185, 120, 0.28);
    box-shadow: none;
    outline: 1px dashed rgba(240, 215, 140, 0.55);
    outline-offset: -1px;
  }

  @keyframes glow-fade {
    from {
      opacity: 0.95;
    }
    to {
      opacity: 0;
    }
  }

  .progress-fill.complete {
    background: linear-gradient(90deg, var(--accent-green-dim), var(--accent-green));
  }

  .progress-shine {
    position: absolute;
    top: 0;
    left: 0;
    right: 0;
    height: 50%;
    background: linear-gradient(180deg, rgba(255,255,255,0.15), transparent);
    border-radius: 3px 3px 0 0;
  }

  .progress-label {
    font-size: 0.75rem;
    font-weight: 500;
    color: var(--text-muted);
    min-width: 2.8rem;
    text-align: right;
    font-variant-numeric: tabular-nums;
  }

  .progress-label.complete {
    color: var(--accent-green);
  }
</style>
