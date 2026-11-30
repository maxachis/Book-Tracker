<script lang="ts">
  // Stands in for the canvas-based BarChart (Chart.js can't draw in jsdom) and
  // exposes the props it was given so tests can assert on them.
  let {
    datasets,
    labels,
    ariaLabel,
    breakdownOnHover = false,
    showLegend = false,
  }: {
    datasets: { label: string; data: number[] }[];
    labels: string[];
    ariaLabel: string;
    breakdownOnHover?: boolean;
    showLegend?: boolean;
  } = $props();
</script>

<div
  data-testid="bar-chart"
  data-chart={ariaLabel}
  data-breakdown-on-hover={String(breakdownOnHover)}
  data-show-legend={String(showLegend)}
  data-labels={JSON.stringify(labels)}
  data-datasets={JSON.stringify(datasets.map((d) => ({ label: d.label, data: d.data })))}
></div>
