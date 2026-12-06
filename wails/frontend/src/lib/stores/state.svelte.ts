import type {
  Book,
  UserSettings,
  View,
  Statistics,
  DailyGoal,
  DailyReadingSummary,
  ReadingSortField,
  SortConfig,
  SortField,
  SortPreference,
} from "../types";
import {
  getActiveBooks,
  getCompletedBooks,
  getAllBooks,
  getSettings,
  getDailyReadingSummary,
  getBookOrder,
  setBookOrder,
  getDailyGoals,
  saveDailyGoal,
  getSortPreferences,
  saveSortPreference,
} from "../services/database";
import { applyCustomOrder } from "../services/ordering";
import { calculateStatistics, defaultDailyGoal } from "../services/calculations";
import {
  DEFAULT_FINISHED_SORT,
  DEFAULT_READING_SORT,
  FINISHED_VIEW,
  READING_VIEW,
  resolveSortPreferences,
  sortReadingBooks,
} from "../services/sorting";
import { dueClock } from "./dueClock.svelte";
import { DEFAULT_LOCATION_STEP } from "../services/countdown";
import { localDateISO } from "../services/dates";

/** Saved sorts are a convenience: if they can't be read, the defaults apply and books still load. */
async function loadSortPreferences(): Promise<SortPreference[]> {
  try {
    return await getSortPreferences();
  } catch (e) {
    console.error("Failed to load saved sorts", e);
    return [];
  }
}

/** A failed save is only logged: the sort is already on screen and works for this session. */
async function rememberSort(preference: SortPreference): Promise<void> {
  try {
    await saveSortPreference(preference);
  } catch (e) {
    console.error(`Failed to save ${preference.view} sort`, e);
  }
}

class AppState {
  books = $state<Book[]>([]);
  completedBooks = $state<Book[]>([]);
  settings = $state<UserSettings>({
    id: 1,
    reading_start_hour: 8,
    reading_end_hour: 22,
    stats_start_date: null,
    location_step: DEFAULT_LOCATION_STEP,
  });
  currentView = $state<View>("active");
  /** Book IDs in the reader's saved order. */
  customOrder = $state<string[]>([]);
  /** How the Reading tab is sorted; saved so it is restored on the next launch. */
  readingSort = $state<SortConfig<ReadingSortField>>(DEFAULT_READING_SORT);
  /** How the Finished tab is sorted; saved so it is restored on the next launch. */
  finishedSort = $state<SortConfig<SortField>>(DEFAULT_FINISHED_SORT);
  isLoading = $state(true);
  error = $state<string | null>(null);
  dailyGoals = $state<Map<string, DailyGoal>>(new Map());
  dailySummary = $state<DailyReadingSummary>({ date: "", books: [] });

  get statistics(): Statistics {
    const allBooks = [...this.books, ...this.completedBooks];
    return calculateStatistics(allBooks, this.settings.stats_start_date);
  }

  /** Reading books in the reader's hand-arranged order (new books first). */
  get orderedBooks(): Book[] {
    return applyCustomOrder(this.books, this.customOrder);
  }

  /**
   * Reading books as the sidebar lists them: the chosen sort over the custom
   * order. Sorting by next page due re-reads the ticking clock, so the list
   * re-sorts as countdowns restart.
   */
  get sortedReadingBooks(): Book[] {
    return sortReadingBooks(this.orderedBooks, {
      config: this.readingSort,
      nextDueAt: (book) => this.#nextDueAt(book),
    });
  }

  #nextDueAt(book: Book): Date | null {
    const goal = this.getDailyGoal(book.id) ?? defaultDailyGoal(book, this.settings);
    return dueClock.deadlineFor({
      bookId: book.id,
      current: book.current_progress,
      goal,
      endHour: this.settings.reading_end_hour,
      progressType: book.progress_type,
      locationStep: this.settings.location_step,
    });
  }

  async loadData() {
    this.isLoading = true;
    this.error = null;
    try {
      const today = localDateISO();
      const [activeBooks, completedBooks, settings, dailySummary, customOrder, dailyGoals, sortPreferences] = await Promise.all([
        getActiveBooks(),
        getCompletedBooks(),
        getSettings(),
        getDailyReadingSummary(today),
        getBookOrder(),
        getDailyGoals(today),
        loadSortPreferences(),
      ]);
      const sorts = resolveSortPreferences(sortPreferences);
      this.readingSort = sorts.reading;
      this.finishedSort = sorts.finished;
      this.dailyGoals = dailyGoals;
      this.books = activeBooks;
      this.completedBooks = completedBooks;
      this.settings = settings;
      this.dailySummary = dailySummary;
      this.customOrder = customOrder;
    } catch (e) {
      this.error = e instanceof Error ? e.message : "Failed to load data";
    } finally {
      this.isLoading = false;
    }
  }

  async refreshDailySummary() {
    try {
      const today = localDateISO();
      this.dailySummary = await getDailyReadingSummary(today);
    } catch (e) {
      this.error = e instanceof Error ? e.message : "Failed to refresh daily summary";
    }
  }

  async refreshBooks() {
    try {
      const today = localDateISO();
      const [activeBooks, completedBooks, dailySummary] = await Promise.all([
        getActiveBooks(),
        getCompletedBooks(),
        getDailyReadingSummary(today),
      ]);
      this.books = activeBooks;
      this.completedBooks = completedBooks;
      this.dailySummary = dailySummary;
    } catch (e) {
      this.error = e instanceof Error ? e.message : "Failed to refresh books";
    }
  }

  async refreshSettings() {
    try {
      this.settings = await getSettings();
    } catch (e) {
      this.error = e instanceof Error ? e.message : "Failed to refresh settings";
    }
  }

  /** Saves a hand-arranged order. */
  async reorderBooks(bookIds: string[]) {
    this.customOrder = bookIds;
    try {
      await setBookOrder(bookIds);
    } catch (e) {
      this.error = e instanceof Error ? e.message : "Failed to save book order";
    }
  }

  /** Shows the new Reading sort at once, then remembers it for next launch. */
  async setReadingSort(config: SortConfig<ReadingSortField>) {
    this.readingSort = config;
    await rememberSort({ view: READING_VIEW, ...config });
  }

  /** Shows the new Finished sort at once, then remembers it for next launch. */
  async setFinishedSort(config: SortConfig<SortField>) {
    this.finishedSort = config;
    await rememberSort({ view: FINISHED_VIEW, ...config });
  }

  setView(view: View) {
    this.currentView = view;
  }

  clearError() {
    this.error = null;
  }

  getDailyGoal(bookId: string): DailyGoal | undefined {
    return this.dailyGoals.get(bookId);
  }

  /** Updates the goal immediately, then saves it for today (best effort). */
  async setDailyGoal(bookId: string, goal: DailyGoal) {
    const newMap = new Map(this.dailyGoals);
    newMap.set(bookId, goal);
    this.dailyGoals = newMap;
    try {
      await saveDailyGoal({ bookId, date: localDateISO(), goal });
    } catch (e) {
      this.error = e instanceof Error ? e.message : "Failed to save daily goal";
    }
  }
}

export const appState = new AppState();
