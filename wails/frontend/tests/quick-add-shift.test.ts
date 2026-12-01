import { describe, expect, it, vi } from "vitest";
import { fireEvent, render } from "@testing-library/svelte";
import QuickAddTile from "../src/lib/components/QuickAddTile.svelte";
import BookCard from "../src/lib/components/BookCard.svelte";
import type { Book, UserSettings } from "../src/lib/types";

function renderTile({ maxAdd, shiftStep = 25 }: { maxAdd?: number; shiftStep?: number } = {}) {
  const onAdd = vi.fn();
  const result = render(QuickAddTile, {
    props: { label: "+1 location", unit: "location", onAdd, maxAdd, shiftStep },
  });
  const tile = result.getByRole("button", { name: "+1 location" });
  const shown = () => tile.querySelector(".plus")?.textContent;
  const badge = () => result.container.querySelector(".burst")?.textContent;
  return { ...result, onAdd, tile, shown, badge };
}

// Locations come in the hundreds, so tapping +1 for each is impractical.
// Holding Shift turns the tile into a bigger step, and the tile shows the
// step it will add so the jump is never a surprise.
describe("QuickAddTile with Shift", () => {
  it("shows the Shift step on the tile while Shift is held, and +1 again once released", async () => {
    const { shown } = renderTile();
    expect(shown()).toBe("+1");
    await fireEvent.keyDown(window, { key: "Shift" });
    expect(shown()).toBe("+25");
    await fireEvent.keyUp(window, { key: "Shift" });
    expect(shown()).toBe("+1");
  });

  it("adds the Shift step for a Shift-click", async () => {
    const { tile, onAdd, badge } = renderTile();
    await fireEvent.click(tile, { shiftKey: true });
    expect(onAdd).toHaveBeenCalledWith(25);
    expect(badge()).toBe("+25");
  });

  it("adds only what's left in the book when that is less than the Shift step", async () => {
    const { tile, onAdd } = renderTile({ maxAdd: 10 });
    await fireEvent.click(tile, { shiftKey: true });
    expect(onAdd).toHaveBeenCalledWith(10);
  });

  // Switching windows while Shift is down never delivers its keyup.
  it("drops back to +1 when the window loses focus with Shift down", async () => {
    const { shown } = renderTile();
    await fireEvent.keyDown(window, { key: "Shift" });
    await fireEvent.blur(window);
    expect(shown()).toBe("+1");
  });

  it("ignores Shift when the tile has no Shift step (pages, percent)", async () => {
    const onAdd = vi.fn();
    const { getByRole } = render(QuickAddTile, { props: { label: "+1 page", unit: "page", onAdd } });
    const tile = getByRole("button", { name: "+1 page" });
    await fireEvent.keyDown(window, { key: "Shift" });
    expect(tile.querySelector(".plus")?.textContent).toBe("+1");
    await fireEvent.click(tile, { shiftKey: true });
    expect(onAdd).toHaveBeenCalledWith(1);
  });

  // A long press used to repeat; it is now just one, like any other click.
  it("adds just one for a long press", async () => {
    vi.useFakeTimers();
    try {
      const { tile, onAdd } = renderTile();
      await fireEvent.pointerDown(tile, { button: 0 });
      vi.advanceTimersByTime(5000);
      await fireEvent.pointerUp(tile);
      await fireEvent.click(tile);
      expect(onAdd).toHaveBeenCalledTimes(1);
      expect(onAdd).toHaveBeenCalledWith(1);
    } finally {
      vi.useRealTimers();
    }
  });
});

describe("BookCard Shift on the +1 tile", () => {
  const settings: UserSettings = { id: 1, reading_start_hour: 8, reading_end_hour: 20, stats_start_date: null };
  const book: Book = {
    id: "book-1",
    title: "Test Book",
    author: null,
    current_progress: 1000,
    total_progress: 1100,
    progress_type: "location",
    target_date: null,
    completed_at: null,
    created_at: "2024-01-01T00:00:00Z",
  };

  function renderCard(overrides: Partial<Book> = {}) {
    const onProgressUpdate = vi.fn().mockResolvedValue(undefined);
    const result = render(BookCard, {
      props: { book: { ...book, ...overrides }, settings, onEdit: vi.fn(), onDelete: vi.fn(), onProgressUpdate },
    });
    return { ...result, onProgressUpdate };
  }

  it("adds 25 locations for a Shift-click on a location book", async () => {
    const { getByRole, onProgressUpdate } = renderCard();
    await fireEvent.click(getByRole("button", { name: "+1 location" }), { shiftKey: true });
    expect(onProgressUpdate).toHaveBeenCalledWith(expect.objectContaining({ id: "book-1" }), 1025);
  });

  it("caps a Shift-click at the book's end", async () => {
    const { getByRole, onProgressUpdate } = renderCard({ current_progress: 1090 });
    await fireEvent.click(getByRole("button", { name: "+1 location" }), { shiftKey: true });
    expect(onProgressUpdate).toHaveBeenCalledWith(expect.objectContaining({ id: "book-1" }), 1100);
  });

  it("still adds one page for a Shift-click on a page book", async () => {
    const { getByRole, onProgressUpdate } = renderCard({ progress_type: "page" });
    await fireEvent.click(getByRole("button", { name: "+1 page" }), { shiftKey: true });
    expect(onProgressUpdate).toHaveBeenCalledWith(expect.objectContaining({ id: "book-1" }), 1001);
  });
});
