<script lang="ts">
  import BarChart from "../lib/components/BarChart.svelte";
  import type { BarChartDataset } from "../lib/components/BarChart.svelte";
  import Dropdown from "../lib/components/Dropdown.svelte";
  import { getReadingStats } from "../lib/services/database";
  import {
    CHART_MEASURE_OPTIONS,
    DEFAULT_CHART_MEASURE,
    DEFAULT_STATS_RANGE,
    STATS_RANGE_OPTIONS,
    buildOverallSeries,
    colorForBook,
    formatAmount,
    formatNumber,
    resolveStatsRange,
    type ChartMeasure,
    type StatsRangePreset,
  } from "../lib/services/stats";
  import { appState } from "../lib/stores/state.svelte";
  import type { ReadingStats } from "../lib/types";

  /** Per measure: the chart's accessible name, the panel's note, and how values read. */
  const MEASURE_DISPLAY: Record<
    ChartMeasure,
    { chartLabel: string; note: string; total: (total: number) => string }
  > = {
    percent: {
      chartLabel: "Daily reading, all books",
      note: "Each day's reading as a percent of its book. Hover a day to see it by book.",
      total: (total) => `Total: ${formatNumber(total)}% of books`,
    },
    pages: {
      chartLabel: "Daily pages read, page books",
      note: "Pages read each day. Books tracked in locations or percent aren't shown. Hover a day to see it by book.",
      total: (total) => `Total: ${formatAmount({ value: total, unit: "pages" })}`,
    },
  };

  let preset = $state<StatsRangePreset>(DEFAULT_STATS_RANGE);
  let measure = $state<ChartMeasure>(DEFAULT_CHART_MEASURE);
  let stats = $state<ReadingStats | null>(null);
  let loadError = $state<string | null>(null);
  // Bumped per request so a slow earlier response can't overwrite a newer one.
  let latestRequest = 0;

  async function load(selected: StatsRangePreset) {
    const request = ++latestRequest;
    try {
      const result = await getReadingStats(resolveStatsRange({ preset: selected }));
      if (request !== latestRequest) return;
      stats = result;
      loadError = null;
    } catch (e) {
      if (request !== latestRequest) return;
      loadError = e instanceof Error ? e.message : String(e);
    }
  }

  $effect(() => {
    if (appState.currentView === "stats") load(preset);
  });

  const sessions = $derived(stats?.sessions ?? []);
  const days = $derived(stats?.days ?? []);
  const overall = $derived(buildOverallSeries({ days, sessions, measure }));
  const display = $derived(MEASURE_DISPLAY[measure]);
  const overallDatasets = $derived<BarChartDataset[]>(
    overall.datasets.map((d, index) => ({
      label: d.title,
      data: d.data,
      color: colorForBook(index),
      formatValue: ({ value, index: day }) =>
        measure === "pages"
          ? formatAmount({ value, unit: d.unit })
          : `${formatNumber(value)}% of book (${formatAmount({ value: d.nativeData[day], unit: d.unit })})`,
    })),
  );

  /** Short axis label, e.g. "3/14", from a YYYY-MM-DD day. */
  function shortDay(iso: string): string {
    const [, month, day] = iso.split("-").map(Number);
    return `${month}/${day}`;
  }
  const dayLabels = $derived(days.map(shortDay));
</script>

<div class="stats-view">
  <div class="stats-header">
    <div>
      <h2 class="stats-title">Stats</h2>
      <p class="stats-sub">How your reading adds up.</p>
    </div>
    <Dropdown
      label="Date range"
      options={STATS_RANGE_OPTIONS}
      value={preset}
      onChange={(value) => (preset = value)}
    />
  </div>

  {#if loadError}
    <div class="empty-state">
      <p>Couldn't load your stats.</p>
      <p class="empty-sub">{loadError}</p>
    </div>
  {:else if stats}
    <div class="tiles">
      <div class="tile" data-testid="tile-books-finished">
        <span class="tile-value">{stats.books_finished}</span>
        <span class="tile-label">Books finished</span>
      </div>
      <div class="tile" data-testid="tile-pages-read">
        <span class="tile-value">{stats.pages_read}</span>
        <span class="tile-label">Pages read</span>
      </div>
    </div>

    {#if sessions.length === 0}
      <div class="empty-state">
        <span class="empty-icon">&#9671;</span>
        <p>No reading logged in this range.</p>
        <p class="empty-sub">Update your progress in Reading to record a session.</p>
      </div>
    {:else}
      <section class="panel">
        <div class="panel-head">
          <h3 class="panel-title">{measure === "pages" ? "Page books" : "All books"}</h3>
          <div class="measure-toggle" role="group" aria-label="Measure reading in">
            {#each CHART_MEASURE_OPTIONS as option (option.value)}
              <button
                type="button"
                class="measure-option"
                aria-pressed={measure === option.value}
                onclick={() => (measure = option.value)}
              >
                {option.label}
              </button>
            {/each}
          </div>
        </div>
        <p class="panel-note">{display.note}</p>
        {#if overallDatasets.length === 0}
          <div class="empty-state compact">
            <p>No reading in pages in this range.</p>
            <p class="empty-sub">Only books tracked in pages show here.</p>
          </div>
        {:else}
          <div class="chart-frame">
            <BarChart
              labels={dayLabels}
              datasets={overallDatasets}
              stacked
              breakdownOnHover
              formatTotal={display.total}
              ariaLabel={display.chartLabel}
            />
          </div>
        {/if}
      </section>
    {/if}
  {/if}
</div>

<style>
  .stats-view {
    max-width: 880px;
  }

  .stats-header {
    display: flex;
    align-items: flex-start;
    justify-content: space-between;
    gap: 1rem;
    margin-bottom: 1.5rem;
  }

  .stats-title {
    font-family: var(--font-display);
    font-size: 1.8rem;
    font-weight: 600;
    color: var(--gold-100);
    margin: 0 0 0.25rem 0;
    letter-spacing: 0.02em;
  }

  .stats-sub {
    margin: 0;
    font-family: var(--font-display);
    font-style: italic;
    font-size: 1rem;
    color: var(--text-muted);
    letter-spacing: 0.03em;
  }

  .tiles {
    display: grid;
    grid-template-columns: repeat(auto-fit, minmax(180px, 1fr));
    gap: 0.75rem;
    margin-bottom: 1.5rem;
  }

  .tile {
    display: flex;
    flex-direction: column;
    gap: 0.25rem;
    background: var(--bg-card);
    border: 1px solid var(--border-subtle);
    border-radius: var(--radius-md);
    padding: 1rem 1.25rem;
  }

  .tile-value {
    font-family: var(--font-display);
    font-size: 2.2rem;
    font-weight: 600;
    color: var(--gold-300);
    line-height: 1;
  }

  .tile-label {
    font-size: 0.75rem;
    letter-spacing: 0.06em;
    text-transform: uppercase;
    color: var(--text-muted);
  }

  .panel {
    background: var(--bg-card);
    border: 1px solid var(--border-subtle);
    border-radius: var(--radius-md);
    padding: 1rem 1.25rem 1.25rem;
    margin-bottom: 1rem;
  }

  .panel-head {
    display: flex;
    align-items: center;
    justify-content: space-between;
    gap: 1rem;
  }

  .measure-toggle {
    display: inline-flex;
    border: 1px solid var(--border-medium);
    border-radius: var(--radius-sm);
    overflow: hidden;
  }

  .measure-option {
    padding: 0.25rem 0.7rem;
    border: none;
    background: transparent;
    color: var(--text-muted);
    font: inherit;
    font-size: 0.75rem;
    cursor: pointer;
    transition:
      color var(--transition-fast),
      background var(--transition-fast);
  }

  .measure-option + .measure-option {
    border-left: 1px solid var(--border-medium);
  }

  .measure-option:hover:not([aria-pressed="true"]) {
    color: var(--text-secondary);
  }

  .measure-option[aria-pressed="true"] {
    background: rgba(212, 185, 120, 0.12);
    color: var(--gold-300);
  }

  .measure-option:focus-visible {
    outline: 2px solid var(--gold-400);
    outline-offset: -2px;
  }

  .panel-title {
    font-family: var(--font-display);
    font-size: 1.2rem;
    font-weight: 500;
    color: var(--text-primary);
    margin: 0;
  }

  .panel-note {
    margin: 0.2rem 0 0.75rem;
    font-size: 0.8rem;
    color: var(--text-muted);
  }

  .chart-frame {
    height: 280px;
  }

  .empty-state {
    display: flex;
    flex-direction: column;
    align-items: center;
    gap: 0.5rem;
    padding: 3rem 2rem;
    color: var(--text-muted);
    text-align: center;
  }

  .empty-state.compact {
    padding: 2rem 1rem;
  }

  .empty-icon {
    font-size: 1.5rem;
    color: var(--gold-600);
    opacity: 0.5;
    margin-bottom: 0.5rem;
  }

  .empty-state p {
    margin: 0;
    font-family: var(--font-display);
    font-style: italic;
    font-size: 1.05rem;
    color: var(--text-secondary);
  }

  .empty-sub {
    font-size: 0.9rem !important;
    color: var(--text-muted) !important;
  }
</style>
