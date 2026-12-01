import { beforeEach, describe, expect, it, vi } from "vitest";
import { fireEvent, render, waitFor } from "@testing-library/svelte";
import type { ReadingStats } from "../src/lib/types";
import { resolveStatsRange } from "../src/lib/services/stats";

const backend = vi.hoisted(() => ({
  stats: {} as ReadingStats,
  getReadingStats: vi.fn(),
}));

vi.mock("../wailsjs/go/main/App", () => ({
  GetReadingStats: (from: string, to: string) => {
    backend.getReadingStats({ from, to });
    return Promise.resolve(backend.stats);
  },
}));

vi.mock("../src/lib/components/BarChart.svelte", async () => ({
  default: (await import("./helpers/BarChartStub.svelte")).default,
}));

import Stats from "../src/views/Stats.svelte";
import { appState } from "../src/lib/stores/state.svelte";

const DAYS = ["2026-03-01", "2026-03-02"];

beforeEach(() => {
  backend.stats = {
    from: DAYS[0],
    to: DAYS[1],
    days: DAYS,
    sessions: [
      { date: "2026-03-01", book_id: "a", title: "Alpha", progress_type: "page", progress_delta: 30, percent_of_book: 10 },
      { date: "2026-03-02", book_id: "b", title: "Beta", progress_type: "percentage", progress_delta: 5, percent_of_book: 5 },
    ],
    pages_read: 30,
    books_finished: 2,
  };
  backend.getReadingStats.mockClear();
  appState.currentView = "stats";
});

const chartData = (el: HTMLElement) => JSON.parse(el.dataset.datasets ?? "[]");
const chartNamed = (container: HTMLElement, name: string) =>
  container.querySelector<HTMLElement>(`[data-chart="${name}"]`)!;

describe("Stats view", () => {
  it("shows how many books were finished and how many pages were read in the range", async () => {
    const { getByTestId } = render(Stats);
    await waitFor(() => expect(getByTestId("tile-books-finished").textContent).toContain("2"));
    expect(getByTestId("tile-pages-read").textContent).toContain("30");
  });

  it("shows an empty state instead of charts when nothing was read in the range", async () => {
    backend.stats = { ...backend.stats, sessions: [], pages_read: 0, books_finished: 0 };
    const { findByText, queryAllByTestId } = render(Stats);
    await findByText(/no reading logged/i);
    expect(queryAllByTestId("bar-chart")).toHaveLength(0);
  });

  it("starts on the last 30 days", async () => {
    render(Stats);
    await waitFor(() => expect(backend.getReadingStats).toHaveBeenCalled());
    expect(backend.getReadingStats.mock.calls[0][0]).toEqual(resolveStatsRange({ preset: "last30" }));
  });

  it("asks for a fresh range when the range is changed", async () => {
    const { getByRole, findByRole } = render(Stats);
    await waitFor(() => expect(backend.getReadingStats).toHaveBeenCalledTimes(1));
    await fireEvent.click(getByRole("combobox", { name: /date range/i }));
    await fireEvent.click(await findByRole("option", { name: "Last 90 days" }));
    await waitFor(() => expect(backend.getReadingStats).toHaveBeenCalledTimes(2));
    expect(backend.getReadingStats.mock.calls[1][0]).toEqual(resolveStatsRange({ preset: "last90" }));
  });

  it("offers the last 7 days as a range", async () => {
    const { getByRole, findByRole } = render(Stats);
    await waitFor(() => expect(backend.getReadingStats).toHaveBeenCalledTimes(1));
    await fireEvent.click(getByRole("combobox", { name: /date range/i }));
    await fireEvent.click(await findByRole("option", { name: "Last 7 days" }));
    await waitFor(() => expect(backend.getReadingStats).toHaveBeenCalledTimes(2));
    expect(backend.getReadingStats.mock.calls[1][0]).toEqual(resolveStatsRange({ preset: "last7" }));
  });

  // All time sends no start so the backend uses the stats start date / earliest log entry.
  it("sends an empty start date for all time", async () => {
    const { getByRole, findByRole } = render(Stats);
    await waitFor(() => expect(backend.getReadingStats).toHaveBeenCalledTimes(1));
    await fireEvent.click(getByRole("combobox", { name: /date range/i }));
    await fireEvent.click(await findByRole("option", { name: "All time" }));
    await waitFor(() => expect(backend.getReadingStats).toHaveBeenCalledTimes(2));
    expect(backend.getReadingStats.mock.calls[1][0].from).toBe("");
  });

  it("charts every book as a percent-of-book stack in the overall chart", async () => {
    const { container } = render(Stats);
    await waitFor(() => expect(chartNamed(container, "Daily reading, all books")).toBeTruthy());
    const overall = chartData(chartNamed(container, "Daily reading, all books"));
    expect(overall).toEqual([
      { label: "Alpha", data: [10, 0] },
      { label: "Beta", data: [0, 5] },
    ]);
  });

  // With many books a colored stack per day is unreadable, so the overall chart
  // shows plain daily totals and reveals the per-book split for the hovered day.
  it("shows plain daily totals in the overall chart, broken down by book only on hover", async () => {
    const { container } = render(Stats);
    await waitFor(() => expect(chartNamed(container, "Daily reading, all books")).toBeTruthy());
    const overall = chartNamed(container, "Daily reading, all books");
    expect(overall.dataset.breakdownOnHover).toBe("true");
    expect(overall.dataset.showLegend).toBe("false");
  });

  // Pages are the one unit that adds up across books, so the chart can switch
  // to a plain pages-per-day count, at the cost of hiding location/percent books.
  it("switches the chart to pages read per day, page books only, and back", async () => {
    backend.stats.sessions.push({
      date: "2026-03-02", book_id: "c", title: "Gamma", progress_type: "page", progress_delta: 12, percent_of_book: 4,
    });
    const { container, getByRole, findByTestId } = render(Stats);
    await findByTestId("bar-chart");
    const chart = () => chartData(container.querySelector<HTMLElement>('[data-testid="bar-chart"]')!);

    await fireEvent.click(getByRole("button", { name: "Pages" }));
    expect(getByRole("button", { name: "Pages" }).getAttribute("aria-pressed")).toBe("true");
    expect(chart()).toEqual([
      { label: "Alpha", data: [30, 0] },
      { label: "Gamma", data: [0, 12] },
    ]);

    await fireEvent.click(getByRole("button", { name: "% of book" }));
    expect(chart()).toHaveLength(3);
  });

  it("says so when the range has reading but none of it is in pages", async () => {
    backend.stats.sessions = backend.stats.sessions.filter((s) => s.progress_type !== "page");
    const { getByRole, findByTestId, findByText, queryAllByTestId } = render(Stats);
    await findByTestId("bar-chart");
    await fireEvent.click(getByRole("button", { name: "Pages" }));
    await findByText(/no reading in pages/i);
    expect(queryAllByTestId("bar-chart")).toHaveLength(0);
  });
});
