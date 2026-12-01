import { describe, expect, it } from "vitest";
import {
  buildOverallSeries,
  BOOK_PALETTE,
  colorForBook,
  formatAmount,
  resolveStatsRange,
  segmentColor,
} from "../src/lib/services/stats";
import type { StatsSession } from "../src/lib/types";

function session(overrides: Partial<StatsSession>): StatsSession {
  return {
    date: "2026-03-02",
    book_id: "a",
    title: "Alpha",
    progress_type: "page",
    progress_delta: 10,
    percent_of_book: 5,
    ...overrides,
  };
}

const DAYS = ["2026-03-01", "2026-03-02", "2026-03-03"];

describe("resolveStatsRange", () => {
  it("covers the last 7 days ending today, inclusive of both ends, across a month boundary", () => {
    expect(resolveStatsRange({ preset: "last7", today: "2026-03-03" })).toEqual({
      from: "2026-02-25",
      to: "2026-03-03",
    });
  });

  it("covers the last 30 days ending today, inclusive of both ends", () => {
    expect(resolveStatsRange({ preset: "last30", today: "2026-03-31" })).toEqual({
      from: "2026-03-02",
      to: "2026-03-31",
    });
  });

  it("covers the last 90 days across a month and year boundary", () => {
    expect(resolveStatsRange({ preset: "last90", today: "2026-02-10" })).toEqual({
      from: "2025-11-13",
      to: "2026-02-10",
    });
  });

  it("covers the last year as 365 days ending today", () => {
    expect(resolveStatsRange({ preset: "lastYear", today: "2026-03-31" })).toEqual({
      from: "2025-04-01",
      to: "2026-03-31",
    });
  });

  // An empty start tells the backend to use the stats start date / earliest log entry.
  it("leaves the start empty for all time", () => {
    expect(resolveStatsRange({ preset: "all", today: "2026-03-31" })).toEqual({
      from: "",
      to: "2026-03-31",
    });
  });

  it("defaults to the local date for today", () => {
    const { to } = resolveStatsRange({ preset: "all" });
    expect(to).toMatch(/^\d{4}-\d{2}-\d{2}$/);
  });
});

describe("buildOverallSeries", () => {
  it("makes one dataset per book with a value for every day, 0 where nothing was read", () => {
    const series = buildOverallSeries({
      days: DAYS,
      sessions: [
        session({ date: "2026-03-01", book_id: "a", percent_of_book: 4 }),
        session({ date: "2026-03-03", book_id: "b", title: "Beta", percent_of_book: 7 }),
      ],
    });
    expect(series.labels).toEqual(DAYS);
    expect(series.datasets).toEqual([
      expect.objectContaining({ bookId: "a", title: "Alpha", data: [4, 0, 0] }),
      expect.objectContaining({ bookId: "b", title: "Beta", data: [0, 0, 7] }),
    ]);
  });

  it("adds up several sessions of one book on the same day", () => {
    const series = buildOverallSeries({
      days: DAYS,
      sessions: [
        session({ percent_of_book: 2 }),
        session({ percent_of_book: 3 }),
      ],
    });
    expect(series.datasets[0].data).toEqual([0, 5, 0]);
  });

  it("carries each book's unit so tooltips can show native amounts", () => {
    const series = buildOverallSeries({
      days: DAYS,
      sessions: [
        session({ date: "2026-03-02", progress_type: "location", progress_delta: 40, percent_of_book: 1 }),
      ],
    });
    expect(series.datasets[0].unit).toBe("locations");
    expect(series.datasets[0].nativeData).toEqual([0, 40, 0]);
  });

  it("returns no datasets when nothing was read", () => {
    expect(buildOverallSeries({ days: DAYS, sessions: [] }).datasets).toEqual([]);
  });

  it("leaves out sessions dated outside the day list", () => {
    const series = buildOverallSeries({
      days: DAYS,
      sessions: [session({ date: "2026-04-01" })],
    });
    expect(series.datasets).toEqual([]);
  });
});

// Pages-only view: a straight count of pages per day. Location and percent
// books have no page count, so they are left out rather than converted.
describe("buildOverallSeries measured in pages", () => {
  it("charts each page book's pages read per day", () => {
    const series = buildOverallSeries({
      days: DAYS,
      measure: "pages",
      sessions: [
        session({ date: "2026-03-01", progress_delta: 12, percent_of_book: 4 }),
        session({ date: "2026-03-01", progress_delta: 8, percent_of_book: 2 }),
      ],
    });
    expect(series.datasets).toEqual([expect.objectContaining({ bookId: "a", data: [20, 0, 0], unit: "pages" })]);
  });

  it("leaves out location and percent books", () => {
    const series = buildOverallSeries({
      days: DAYS,
      measure: "pages",
      sessions: [
        session({ book_id: "loc", progress_type: "location", progress_delta: 300 }),
        session({ book_id: "pct", progress_type: "percentage", progress_delta: 5 }),
        session({ book_id: "pg", progress_type: "page", progress_delta: 9 }),
      ],
    });
    expect(series.datasets.map((d) => d.bookId)).toEqual(["pg"]);
  });
});

describe("colorForBook", () => {
  it("gives neighbouring books different colors", () => {
    expect(colorForBook(0)).not.toBe(colorForBook(1));
  });

  it("cycles back to the first color when there are more books than colors", () => {
    expect(colorForBook(BOOK_PALETTE.length)).toBe(colorForBook(0));
  });
});

// The overall chart reads as one plain bar per day; a day's per-book split only
// shows while that day is hovered, so many books don't turn every bar into confetti.
describe("segmentColor", () => {
  const colors = { bookColor: "#book", collapsedColor: "#plain" };

  it("draws every day in the plain bar color when no day is hovered", () => {
    expect(segmentColor({ ...colors, dayIndex: 2, revealedDay: null })).toBe("#plain");
  });

  it("draws the hovered day in each book's own color", () => {
    expect(segmentColor({ ...colors, dayIndex: 2, revealedDay: 2 })).toBe("#book");
  });

  it("keeps other days plain while one day is hovered", () => {
    expect(segmentColor({ ...colors, dayIndex: 1, revealedDay: 2 })).toBe("#plain");
  });
});

describe("formatAmount", () => {
  it("puts a space between a count and its unit", () => {
    expect(formatAmount({ value: 12, unit: "pages" })).toBe("12 pages");
  });

  it("writes percentages with the sign attached, like 3%", () => {
    expect(formatAmount({ value: 3, unit: "%" })).toBe("3%");
  });

  it("shows fractional amounts to one decimal place", () => {
    expect(formatAmount({ value: 2.345, unit: "%" })).toBe("2.3%");
  });
});
