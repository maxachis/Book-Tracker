import type { ProgressType, StatsSession } from "../types";
import { getProgressLabel } from "./calculations";
import { localDateISO } from "./dates";

export type StatsRangePreset = "last7" | "last30" | "last90" | "lastYear" | "all";

export const DEFAULT_STATS_RANGE: StatsRangePreset = "last30";

export const STATS_RANGE_OPTIONS: { value: StatsRangePreset; label: string }[] = [
  { value: "last7", label: "Last 7 days" },
  { value: "last30", label: "Last 30 days" },
  { value: "last90", label: "Last 90 days" },
  { value: "lastYear", label: "Last year" },
  { value: "all", label: "All time" },
];

/** Days a preset spans, counting today. "all" has no fixed span. */
const PRESET_SPAN_DAYS: Record<Exclude<StatsRangePreset, "all">, number> = {
  last7: 7,
  last30: 30,
  last90: 90,
  lastYear: 365,
};

/**
 * Categorical colors for one-per-book stacks on the dark background: the app's
 * golds and accent hues (see the custom properties in App.svelte) plus a few
 * cool tones so neighbouring stack segments stay distinguishable.
 */
export const BOOK_PALETTE: readonly string[] = [
  "#d4b978", // --gold-300
  "#7ab67a", // --accent-green
  "#a882c4", // --accent-purple
  "#6fb3b8", // teal
  "#c47272", // --accent-red
  "#7a9fd4", // blue
  "#d4a04a", // --accent-amber
  "#d98ca3", // rose
];

/** The color for the nth book, cycling when there are more books than colors. */
export function colorForBook(index: number): string {
  return BOOK_PALETTE[index % BOOK_PALETTE.length];
}

/**
 * Fill for one book's segment of one day's bar in a chart that shows plain daily
 * totals and reveals the per-book split only for the hovered day.
 */
export function segmentColor(options: {
  dayIndex: number;
  revealedDay: number | null;
  bookColor: string;
  collapsedColor: string;
}): string {
  return options.dayIndex === options.revealedDay ? options.bookColor : options.collapsedColor;
}

/** Unit label that attaches to its number with no space ("3%", not "3 %"). */
const ATTACHED_UNIT = "%";

/** A number for display: whole numbers as-is, fractions to one decimal. */
export function formatNumber(value: number): string {
  return Number.isInteger(value) ? String(value) : value.toFixed(1);
}

/** An amount with its unit, e.g. "12 pages" or "3%". */
export function formatAmount(options: { value: number; unit: string }): string {
  const separator = options.unit === ATTACHED_UNIT ? "" : " ";
  return `${formatNumber(options.value)}${separator}${options.unit}`;
}

export interface StatsRange {
  from: string;
  to: string;
}

/** Local-calendar date shifted by whole days, as YYYY-MM-DD (DST-safe: works on y/m/d, not ms). */
function shiftLocalDate(options: { iso: string; days: number }): string {
  const [year, month, day] = options.iso.split("-").map(Number);
  const shifted = new Date(year, month - 1, day + options.days);
  const y = shifted.getFullYear();
  const m = String(shifted.getMonth() + 1).padStart(2, "0");
  const d = String(shifted.getDate()).padStart(2, "0");
  return `${y}-${m}-${d}`;
}

/** Turns a preset into from/to local dates. "all" leaves `from` empty so the backend picks the start. */
export function resolveStatsRange(options: { preset: StatsRangePreset; today?: string }): StatsRange {
  const to = options.today ?? localDateISO();
  if (options.preset === "all") return { from: "", to };
  const from = shiftLocalDate({ iso: to, days: 1 - PRESET_SPAN_DAYS[options.preset] });
  return { from, to };
}

export interface OverallDataset {
  bookId: string;
  title: string;
  unit: string;
  /** Each day's bar value in the chosen measure (percent of book, or pages), aligned with `labels`. */
  data: number[];
  /** Amount read each day in the book's own unit, aligned with `data`. */
  nativeData: number[];
}

export interface OverallSeries {
  labels: string[];
  datasets: OverallDataset[];
}

/** One zeroed row per day, keyed by date, for summing sessions into. */
function dayIndex(days: string[]): Map<string, number> {
  return new Map(days.map((day, index) => [day, index]));
}

/**
 * What the overall chart's bars measure: each day's reading as a percent of its
 * book (every book), or as a page count (only books tracked in pages, since
 * locations and percents don't convert to pages).
 */
export type ChartMeasure = "percent" | "pages";

export const DEFAULT_CHART_MEASURE: ChartMeasure = "percent";

export const CHART_MEASURE_OPTIONS: { value: ChartMeasure; label: string }[] = [
  { value: "percent", label: "% of book" },
  { value: "pages", label: "Pages" },
];

const PAGE_PROGRESS_TYPE: ProgressType = "page";

/** Stacked-bar input: one dataset per book that has reading, a value for every day. */
export function buildOverallSeries(options: {
  days: string[];
  sessions: StatsSession[];
  measure?: ChartMeasure;
}): OverallSeries {
  const { days, sessions, measure = DEFAULT_CHART_MEASURE } = options;
  const index = dayIndex(days);
  const byBook = new Map<string, OverallDataset>();
  for (const s of sessions) {
    if (measure === "pages" && s.progress_type !== PAGE_PROGRESS_TYPE) continue;
    const slot = index.get(s.date);
    if (slot === undefined) continue;
    let dataset = byBook.get(s.book_id);
    if (!dataset) {
      dataset = {
        bookId: s.book_id,
        title: s.title,
        unit: getProgressLabel(s.progress_type),
        data: days.map(() => 0),
        nativeData: days.map(() => 0),
      };
      byBook.set(s.book_id, dataset);
    }
    dataset.data[slot] += measure === "pages" ? s.progress_delta : s.percent_of_book;
    dataset.nativeData[slot] += s.progress_delta;
  }
  return { labels: days, datasets: [...byBook.values()] };
}
