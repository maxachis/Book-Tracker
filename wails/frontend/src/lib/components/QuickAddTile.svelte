<script lang="ts">
  import { onDestroy } from "svelte";

  interface Props {
    /** Accessible name, e.g. "+1 page"; the -1 button reads the same with a minus. */
    label: string;
    /** Small word under the "+1", e.g. "page". */
    unit: string;
    /** Called with how much to add: 1 for a click, the Shift step for a Shift-click. */
    onAdd: (amount: number) => void;
    /** Called with how much to take back, the same way. */
    onRemove?: (amount: number) => void;
    /** The most one press can add (what's left in the book). */
    maxAdd?: number;
    /** The most one press can take back (progress so far). */
    maxRemove?: number;
    /** How much a press counts for while Shift is held; Shift does nothing when omitted. */
    shiftStep?: number;
    disabled?: boolean;
    removeDisabled?: boolean;
  }

  let {
    label,
    unit,
    onAdd,
    onRemove,
    maxAdd = Infinity,
    maxRemove = Infinity,
    shiftStep,
    disabled = false,
    removeDisabled = false,
  }: Props = $props();

  const removeLabel = $derived(label.replace(/^\+/, "-"));

  type Direction = "add" | "remove";
  const SIGN: Record<Direction, 1 | -1> = { add: 1, remove: -1 };
  const SHIFT_KEY = "Shift";

  /** How long after the last press the running count waits before floating off. */
  const BURST_IDLE_MS = 1000;
  /** Matches the length of the badge's float-off animation. */
  const BURST_LEAVE_MS = 450;

  /** Net change of the current burst: presses up count +, presses down count -. */
  let burstCount = $state(0);
  let showBurst = $state(false);
  let leaving = $state(false);
  /** Bumped on every press so the badge's pop animation replays. */
  let popKey = $state(0);
  let held = $state(false);
  let idleTimer: ReturnType<typeof setTimeout> | undefined;
  let leaveTimer: ReturnType<typeof setTimeout> | undefined;

  /** Whether Shift is down, so the tiles can show the bigger step before the click. */
  let shiftDown = $state(false);
  const step = $derived(shiftDown && shiftStep ? shiftStep : 1);

  function clearTimers() {
    clearTimeout(idleTimer);
    clearTimeout(leaveTimer);
  }

  function countPress(delta: number) {
    leaving = false;
    showBurst = true;
    burstCount += delta;
    popKey += 1;
    scheduleBurstFade();
  }

  /** Floats the running count off after a quiet spell. */
  function scheduleBurstFade() {
    clearTimers();
    idleTimer = setTimeout(() => {
      leaving = true;
      leaveTimer = setTimeout(() => {
        burstCount = 0;
        showBurst = false;
        leaving = false;
      }, BURST_LEAVE_MS);
    }, BURST_IDLE_MS);
  }

  const burstText = $derived(burstCount < 0 ? `\u2212${-burstCount}` : `+${burstCount}`);

  function isBlocked(direction: Direction): boolean {
    return direction === "add" ? disabled : removeDisabled || !onRemove;
  }

  function report(direction: Direction, amount: number) {
    if (direction === "add") onAdd(amount);
    else onRemove?.(amount);
  }

  /** One press's amount: the Shift step on a Shift-click, capped at what the book allows. */
  function amountFor(options: { direction: Direction; shiftKey: boolean }): number {
    if (!options.shiftKey || !shiftStep) return 1;
    const limit = options.direction === "add" ? maxAdd : maxRemove;
    return Math.min(shiftStep, limit);
  }

  function handleClick(e: MouseEvent, direction: Direction) {
    if (isBlocked(direction)) return;
    const amount = amountFor({ direction, shiftKey: e.shiftKey });
    if (amount <= 0) return;
    countPress(SIGN[direction] * amount);
    report(direction, amount);
  }

  // Keyboard presses get the same held look as a mouse press.
  function handleKeyDown(e: KeyboardEvent) {
    if (e.key === " " || e.key === "Enter") held = true;
  }

  onDestroy(clearTimers);
</script>

<svelte:window
  onkeydown={(e) => {
    if (e.key === SHIFT_KEY) shiftDown = true;
  }}
  onkeyup={(e) => {
    if (e.key === SHIFT_KEY) shiftDown = false;
  }}
  onblur={() => (shiftDown = false)}
/>

<div class="tile-wrap">
  <button
    type="button"
    class="quick-add-tile"
    class:held
    aria-label={label}
    {disabled}
    onclick={(e) => handleClick(e, "add")}
    onkeydown={handleKeyDown}
    onkeyup={() => (held = false)}
    onblur={() => (held = false)}
  >
    <span class="plus" aria-hidden="true">+{step}</span>
    <span class="unit" aria-hidden="true">{unit}</span>
  </button>
  {#if onRemove}
    <button
      type="button"
      class="quick-remove"
      aria-label={removeLabel}
      disabled={removeDisabled}
      onclick={(e) => handleClick(e, "remove")}
    >
      <span aria-hidden="true">&minus;{step}</span>
    </button>
  {/if}
  {#if showBurst}
    {#key popKey}
      <span class="burst" class:leaving class:negative={burstCount < 0} aria-hidden="true">{burstText}</span>
    {/key}
  {/if}
</div>

<style>
  /* The big +1 fills the cell; the squat -1 sits underneath. */
  .tile-wrap {
    position: relative;
    display: flex;
    flex-direction: column;
    gap: 0.3rem;
    height: 100%;
  }

  .quick-add-tile {
    flex: 1;
    display: flex;
    flex-direction: column;
    align-items: center;
    justify-content: center;
    gap: 0.1rem;
    min-width: 6.5rem;
    padding: 0.45rem 1rem;
    border: 1px solid var(--border-gold);
    border-radius: var(--radius-md);
    background: rgba(212, 185, 120, 0.08);
    color: var(--gold-300);
    font: inherit;
    cursor: pointer;
    user-select: none;
    -webkit-tap-highlight-color: transparent;
    /* The springy curve is for the release; the press itself is near-instant. */
    transition:
      background var(--transition-fast),
      border-color var(--transition-fast),
      transform 280ms cubic-bezier(0.34, 1.8, 0.64, 1);
  }

  .quick-add-tile:hover:not(:disabled) {
    background: rgba(212, 185, 120, 0.12);
    border-color: var(--gold-500);
  }

  .quick-add-tile:focus-visible {
    outline: 2px solid var(--gold-400);
    outline-offset: 2px;
  }

  .quick-add-tile:active:not(:disabled),
  .quick-add-tile.held:not(:disabled) {
    transform: translateY(1px) scale(0.95);
    transition-duration: 60ms;
    background: rgba(212, 185, 120, 0.12);
  }

  .quick-add-tile:disabled {
    cursor: default;
  }

  .quick-remove {
    flex: none;
    height: 1.5rem;
    border: 1px solid var(--border-medium);
    border-radius: var(--radius-sm);
    background: transparent;
    color: var(--text-muted);
    font: inherit;
    font-size: 0.8rem;
    font-weight: 600;
    font-variant-numeric: lining-nums;
    line-height: 1;
    cursor: pointer;
    user-select: none;
    -webkit-tap-highlight-color: transparent;
    transition:
      color var(--transition-fast),
      border-color var(--transition-fast),
      transform 280ms cubic-bezier(0.34, 1.8, 0.64, 1);
  }

  .quick-remove:hover:not(:disabled) {
    color: var(--gold-300);
    border-color: var(--gold-500);
  }

  .quick-remove:focus-visible {
    outline: 2px solid var(--gold-400);
    outline-offset: 2px;
  }

  .quick-remove:active:not(:disabled) {
    transform: translateY(1px) scale(0.97);
    transition-duration: 60ms;
  }

  .quick-remove:disabled {
    cursor: default;
    opacity: 0.4;
  }

  .plus {
    font-family: var(--font-display);
    font-size: 1.9rem;
    font-weight: 700;
    line-height: 1;
    color: var(--gold-200);
    /* The display face's default old-style "1" reads as an "I". */
    font-variant-numeric: lining-nums;
  }

  .unit {
    font-size: 0.66rem;
    font-weight: 600;
    text-transform: uppercase;
    letter-spacing: 0.1em;
  }

  .burst {
    position: absolute;
    right: -0.4rem;
    top: -0.75rem;
    padding: 0.12rem 0.45rem;
    border-radius: 999px;
    background: var(--gold-400);
    color: var(--bg-deep);
    font-size: 0.75rem;
    font-weight: 600;
    font-variant-numeric: tabular-nums;
    box-shadow: var(--shadow-md);
    pointer-events: none;
    animation: pop 220ms cubic-bezier(0.34, 1.56, 0.64, 1);
  }

  /* A net decrease reads as a correction, not a gain. */
  .burst.negative {
    background: var(--bg-surface);
    color: var(--gold-300);
    border: 1px solid var(--border-medium);
  }

  .burst.leaving {
    animation: leave 450ms ease-in forwards;
  }

  @keyframes pop {
    from {
      transform: scale(1.3);
    }
  }

  @keyframes leave {
    to {
      opacity: 0;
      transform: translateY(-14px);
    }
  }

  @media (prefers-reduced-motion: reduce) {
    .quick-add-tile:active:not(:disabled),
    .quick-add-tile.held:not(:disabled),
    .quick-remove:active:not(:disabled) {
      transform: none;
    }
    .burst {
      animation: none;
    }
    .burst.leaving {
      animation: fade-out 300ms linear forwards;
    }
    @keyframes fade-out {
      to {
        opacity: 0;
      }
    }
  }
</style>
