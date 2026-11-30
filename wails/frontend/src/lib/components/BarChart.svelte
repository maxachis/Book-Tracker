<script lang="ts" module>
  import {
    BarController,
    BarElement,
    CategoryScale,
    Chart,
    Legend,
    LinearScale,
    Tooltip,
  } from "chart.js";

  Chart.register(BarController, BarElement, CategoryScale, LinearScale, Tooltip, Legend);

  export interface BarChartDataset {
    label: string;
    data: number[];
    color: string;
    /** Text for a bar's tooltip value; defaults to the bare number. */
    formatValue?: (options: { value: number; index: number }) => string;
  }
</script>

<script lang="ts">
  import { onMount } from "svelte";
  import { segmentColor } from "../services/stats";

  /** Theme token for the plain bars of a chart that reveals its breakdown on hover. */
  const COLLAPSED_BAR_TOKEN = "--gold-500";
  /** Pixels each stacked segment grows by so same-colored segments meet without anti-aliased seams. */
  const SEAMLESS_STACK_INFLATE_PX = 1;

  interface Props {
    labels: string[];
    datasets: BarChartDataset[];
    /** Stacks the datasets into one bar per label instead of grouping them. */
    stacked?: boolean;
    showLegend?: boolean;
    /**
     * Draws each stacked bar as one plain total and colors its datasets only
     * while that bar is hovered, so many datasets don't clutter every bar.
     */
    breakdownOnHover?: boolean;
    /** Tooltip footer for a hovered bar's total; no footer when omitted. */
    formatTotal?: (total: number) => string;
    /** Accessible description of what the chart shows. */
    ariaLabel: string;
  }

  let {
    labels,
    datasets,
    stacked = false,
    showLegend = false,
    breakdownOnHover = false,
    formatTotal,
    ariaLabel,
  }: Props = $props();

  let canvas = $state<HTMLCanvasElement | null>(null);
  let chart: Chart<"bar"> | null = null;
  /** The bar currently shown broken down; plain (not $state) because Chart.js redraws it. */
  let revealedDay: number | null = null;
  /**
   * Whether the pointer is over the canvas. Chart.js handles pointer events a
   * frame late and replays the last in-chart position on every redraw, so its
   * hover callback can re-reveal a bar after the pointer has already left.
   */
  let pointerInside = false;

  /** Reads a theme token so the chart follows the app's custom properties. */
  function cssVar(name: string): string {
    return getComputedStyle(document.documentElement).getPropertyValue(name).trim();
  }

  function fillFor(color: string) {
    if (!breakdownOnHover) return color;
    const collapsedColor = cssVar(COLLAPSED_BAR_TOKEN);
    return (ctx: { dataIndex: number }) =>
      segmentColor({ dayIndex: ctx.dataIndex, revealedDay, bookColor: color, collapsedColor });
  }

  /** Re-colors the chart when the pointer moves onto a different bar (or off the chart). */
  function revealBar(index: number | null) {
    if (index === revealedDay) return;
    revealedDay = index;
    chart?.update("none");
  }

  function chartData() {
    return {
      labels,
      datasets: datasets.map((d) => ({
        label: d.label,
        data: d.data,
        backgroundColor: fillFor(d.color),
        hoverBackgroundColor: fillFor(d.color),
        borderRadius: stacked ? 0 : 2,
        inflateAmount: breakdownOnHover ? SEAMLESS_STACK_INFLATE_PX : ("auto" as const),
        maxBarThickness: 28,
      })),
    };
  }

  function chartOptions() {
    const textMuted = cssVar("--text-muted");
    const textSecondary = cssVar("--text-secondary");
    const grid = cssVar("--border-subtle");
    const fontFamily = cssVar("--font-body");
    const font = { family: fontFamily, size: 11 };
    return {
      responsive: true,
      maintainAspectRatio: false,
      animation: false as const,
      // A whole day's column is one hover target, so every book of that day is in the tooltip.
      interaction: breakdownOnHover
        ? { mode: "index" as const, intersect: false }
        : { mode: "nearest" as const, intersect: true },
      onHover: breakdownOnHover
        ? (_event: unknown, elements: { index: number }[]) =>
            revealBar(pointerInside ? (elements[0]?.index ?? null) : null)
        : undefined,
      scales: {
        x: {
          stacked,
          ticks: { color: textMuted, font, maxRotation: 0, autoSkip: true, maxTicksLimit: 10 },
          grid: { display: false },
          border: { color: cssVar("--border-medium") },
        },
        y: {
          stacked,
          beginAtZero: true,
          ticks: { color: textMuted, font },
          grid: { color: grid },
          border: { display: false },
        },
      },
      plugins: {
        legend: {
          display: showLegend,
          position: "bottom" as const,
          labels: { color: textSecondary, font, boxWidth: 10, boxHeight: 10 },
        },
        tooltip: {
          backgroundColor: cssVar("--bg-surface"),
          borderColor: cssVar("--border-gold"),
          borderWidth: 1,
          titleColor: cssVar("--gold-200"),
          bodyColor: cssVar("--text-primary"),
          titleFont: { family: fontFamily, size: 12 },
          bodyFont: { family: fontFamily, size: 12 },
          footerColor: cssVar("--gold-200"),
          footerFont: { family: fontFamily, size: 12, weight: "normal" as const },
          // Books not read that day would only add "0" rows.
          // List top segment first, matching the stack as it's drawn.
          itemSort: (a: { datasetIndex: number }, b: { datasetIndex: number }) =>
            stacked ? b.datasetIndex - a.datasetIndex : a.datasetIndex - b.datasetIndex,
          filter: (item: { parsed: { y: number | null } }) => !breakdownOnHover || (item.parsed.y ?? 0) > 0,
          callbacks: {
            footer(items: { parsed: { y: number | null } }[]) {
              if (!formatTotal || items.length < 2) return "";
              return formatTotal(items.reduce((sum, item) => sum + (item.parsed.y ?? 0), 0));
            },
            label(item: { datasetIndex: number; dataIndex: number; parsed: { y: number | null } }) {
              const dataset = datasets[item.datasetIndex];
              const value = item.parsed.y ?? 0;
              const text = dataset.formatValue?.({ value, index: item.dataIndex }) ?? String(value);
              return `${dataset.label}: ${text}`;
            },
          },
        },
      },
    };
  }

  onMount(() => {
    if (!canvas) return;
    chart = new Chart(canvas, { type: "bar", data: chartData(), options: chartOptions() });
    return () => {
      chart?.destroy();
      chart = null;
    };
  });

  $effect(() => {
    // Track every prop so a change re-renders the chart.
    const nextData = chartData();
    const nextOptions = chartOptions();
    if (!chart) return;
    chart.data = nextData;
    chart.options = nextOptions;
    chart.update();
  });
</script>

<div class="chart-box" role="img" aria-label={ariaLabel}>
  <canvas
    bind:this={canvas}
    onmouseenter={() => (pointerInside = true)}
    onmouseleave={() => {
      pointerInside = false;
      revealBar(null);
    }}
  ></canvas>
</div>

<style>
  .chart-box {
    position: relative;
    width: 100%;
    height: 100%;
    min-height: 0;
  }
</style>
