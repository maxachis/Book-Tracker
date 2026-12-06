import { beforeEach, describe, expect, it, vi } from "vitest";
import { DEFAULT_FINISHED_SORT, DEFAULT_READING_SORT } from "../src/lib/services/sorting";

const backend = vi.hoisted(() => ({
  saved: [] as { view: string; field: string; direction: string }[],
  failLoad: false,
  failSave: false,
  setSortPreference: vi.fn(),
}));

vi.mock("../wailsjs/go/main/App", () => {
  const ok = <T>(v: T) => Promise.resolve(v);
  return {
    ListActiveBooks: () =>
      ok([
        {
          id: "a",
          title: "A",
          author: null,
          current_progress: 1,
          total_progress: 10,
          progress_type: "page",
          target_date: null,
          completed_at: null,
          created_at: "2026-01-01T00:00:00Z",
        },
      ]),
    ListCompletedBooks: () => ok([]),
    GetSettings: () => ok({ id: 1, reading_start_hour: 8, reading_end_hour: 22, stats_start_date: null }),
    GetDailyReadingSummary: (date: string) => ok({ date, books: [] }),
    GetBookOrder: () => ok([]),
    GetDailyGoals: () => ok([]),
    GetSortPreferences: () =>
      backend.failLoad ? Promise.reject(new Error("db locked")) : ok(backend.saved),
    SetSortPreference: (pref: unknown) => {
      backend.setSortPreference(pref);
      return backend.failSave ? Promise.reject(new Error("disk full")) : ok(undefined);
    },
  };
});

import { appState } from "../src/lib/stores/state.svelte";

beforeEach(() => {
  backend.saved = [];
  backend.failLoad = false;
  backend.failSave = false;
  backend.setSortPreference.mockClear();
  appState.readingSort = DEFAULT_READING_SORT;
  appState.finishedSort = DEFAULT_FINISHED_SORT;
  vi.spyOn(console, "error").mockImplementation(() => {});
});

describe("restoring saved sorts on load", () => {
  // The reader's last choice on each tab must survive an app restart.
  it("applies the saved sort to the Reading and Finished tabs", async () => {
    backend.saved = [
      { view: "reading", field: "target_date", direction: "desc" },
      { view: "finished", field: "title", direction: "asc" },
    ];
    await appState.loadData();
    expect(appState.readingSort).toEqual({ field: "target_date", direction: "desc" });
    expect(appState.finishedSort).toEqual({ field: "title", direction: "asc" });
  });

  it("keeps the defaults when nothing was saved", async () => {
    await appState.loadData();
    expect(appState.readingSort).toEqual(DEFAULT_READING_SORT);
    expect(appState.finishedSort).toEqual(DEFAULT_FINISHED_SORT);
  });

  // A stale or hand-edited row must never break the list.
  it("falls back to the defaults for values it does not recognise", async () => {
    backend.saved = [
      { view: "reading", field: "author", direction: "asc" },
      { view: "finished", field: "title", direction: "upwards" },
    ];
    await appState.loadData();
    expect(appState.readingSort).toEqual(DEFAULT_READING_SORT);
    expect(appState.finishedSort).toEqual(DEFAULT_FINISHED_SORT);
  });

  // Sort memory is a nicety; it must not stop the books from showing.
  it("still loads books, with default sorts, when the preferences cannot be read", async () => {
    backend.failLoad = true;
    await appState.loadData();
    expect(appState.books).toHaveLength(1);
    expect(appState.error).toBeNull();
    expect(appState.isLoading).toBe(false);
    expect(appState.readingSort).toEqual(DEFAULT_READING_SORT);
    expect(appState.finishedSort).toEqual(DEFAULT_FINISHED_SORT);
  });
});

describe("saving a sort change", () => {
  it("saves a Reading sort change under the reading view", async () => {
    await appState.setReadingSort({ field: "next_due", direction: "desc" });
    expect(appState.readingSort).toEqual({ field: "next_due", direction: "desc" });
    expect(backend.setSortPreference).toHaveBeenCalledWith({
      view: "reading",
      field: "next_due",
      direction: "desc",
    });
  });

  it("saves a Finished sort change under the finished view", async () => {
    await appState.setFinishedSort({ field: "progress", direction: "asc" });
    expect(appState.finishedSort).toEqual({ field: "progress", direction: "asc" });
    expect(backend.setSortPreference).toHaveBeenCalledWith({
      view: "finished",
      field: "progress",
      direction: "asc",
    });
  });

  // The sort is already on screen; a failed save should not undo it.
  it("keeps the new sort on screen and logs when saving fails", async () => {
    backend.failSave = true;
    await appState.setFinishedSort({ field: "title", direction: "desc" });
    expect(appState.finishedSort).toEqual({ field: "title", direction: "desc" });
    expect(console.error).toHaveBeenCalled();
    expect(appState.error).toBeNull();
  });
});
