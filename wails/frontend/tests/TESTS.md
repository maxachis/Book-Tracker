# Tests

## calculations.test.ts

Tests for the reading goal calculation and statistics services.

- **calculateReadingGoal**: Verifies that reading goals are calculated correctly based on target dates, current progress, and reading hours configuration. Includes tests that today is counted as an available reading day in daysRemaining.
- **calculateReadingGoal with dailyGoal**: Tests that pagesPerHourToday uses the daily goal's remaining pages when provided, returns 0 when daily goal is achieved, and falls back to default calculation when no daily goal is provided.
- **calculateStatistics**: Tests book statistics aggregation including filtering by start date.
- **getProgressLabel**: Tests progress type label mapping (page, location, percentage).
- **formatProgress**: Tests formatting of progress display strings.
- **getProgressPercentage**: Tests percentage calculation for book progress.
- **tomorrowGoalAmount**: Verifies tomorrow's amount spreads what's left over tomorrow through the target date (rounded up), asks for everything when the target is today or past, falls back to a tenth of what's left without a target, and is zero for a finished book.
- **tomorrowGoalDrop**: Verifies how much more reading today lowers tomorrow's goal by one whole unit and how far through that stretch today's reading is, for an even target-date pace, an uneven one rounded up, the no-target fallback, a target today or past (every unit counts), and nothing once the book is finished.

## dates.test.ts

Tests for date formatting utilities that avoid timezone-related display bugs.

- **formatLocalDate**: Verifies that YYYY-MM-DD date strings are displayed as the correct local date (not shifted by UTC parsing), and that full datetime strings are handled normally.

## daily-goals.test.ts

Tests for daily goal state management and persistence logic.

- **DailyGoal type and operations**: Verifies the DailyGoal data structure and progress calculations.
- **DailyGoals Map operations**: Tests the Map-based storage for daily goals keyed by book ID.
- **Daily goal persistence across tab switches**: Verifies that daily goals persist in shared state when switching between tabs.

## daily-goal-math.test.ts

Tests for the shared daily-goal math used by both the sidebar and the book card.

- **defaultDailyGoal**: Verifies the default goal starts at current progress, aims for the target-date pace (or 10% of what remains without one), and never runs past the book's total.
- **dailyGoalPercentage**: Verifies today's progress percentage is clamped to 0–100 and that an empty range counts as complete.
- **splitTodaysProgress**: Verifies the Overall Progress bar's split at the Daily Goal's Start: before-today and today shares of the book, how much was read today, and that progress behind the day's start or a zero-total book never draws a today stretch.

## editable-field.test.ts

Tests for the click-to-edit field used for a book's title, author, end and target date.

- **EditableField**: Verifies it shows text until clicked, saves on Enter or blur, discards on Escape, skips unchanged or empty-required values, can open already editing with its text focused and selected, shows a placeholder when empty, and edits the raw value behind formatted display text.

## book-sidebar.test.ts

Tests for the Reading tab's book sidebar.

- **BookSidebar**: Verifies every book is listed by title (no author) with its target date, when set, on the title row; that a book short of today's goal shows only today's bar plus a next-page countdown that ticks each second and matches the open card's; that a book whose goal is met is marked as such and shows the overall bar plus tomorrow's amount; that clicking reports the selected book; and that the selected entry is marked.

## book-card-inline-edit.test.ts

Tests for in-place editing on the book card shown on the Reading tab.

- **BookCard inline editing**: Verifies title, author, end page and target date are edited in place and saved as partial updates, that missing author/target date show an "add" prompt, that the tracking unit (pages/locations/percentage) can be changed, and that no separate Edit button appears. The target date is picked from a calendar that opens on the book's month, saves the chosen day, closes on Escape or an outside click without saving, and marks days other reading books already target.

## book-form-date.test.ts

Tests for picking the target date on the book form (used when editing a finished book) with the shared calendar.

- **BookForm target date calendar**: Verifies the picked day is what the form submits, that a set date can be cleared so none is saved (and no clear button appears without one), that opening the calendar doesn't submit the form, and that days other reading books target are marked while the book's own date is not.

## ordering.test.ts

Tests for arranging books in the reader's hand-picked order.

- **applyCustomOrder**: Verifies the saved order is followed, that with no saved order the list is newest-first, that books missing from the saved order (just added) go on top, and that stale saved IDs are ignored.
- **moveItem**: Verifies moving an item up or down, clamping past either end, and that the input list isn't mutated.

## book-sidebar-reorder.test.ts

Tests for reordering books in the Reading tab sidebar.

- **BookSidebar drag to reorder**: Verifies dragging up or down reports the new order, that ending a drag doesn't also select the book, that click jitter stays a click, that dropping in place reports nothing, and that Alt+Arrow keys move a book one place.
- **BookSidebar drag ghost**: Verifies a ghost of the dragged book follows the pointer (keeping the grab point under it) while its list slot shows as a placeholder, and that the ghost disappears on drop and never appears for a plain click.

## sort-controls.test.ts

Tests for the sort control shared by the Finished and Reading tabs.

- **SortControls**: Verifies the control is labelled "Sort", offers no Custom order on the Finished tab, reports a newly chosen field while keeping the direction, shows the direction as a bare arrow (named Ascending/Descending for screen readers and the tooltip), flips the direction when the arrow is clicked, and hides the arrow in Custom order.

## sorting.test.ts

Tests for how the Reading tab's sort options order books.

- **sortReadingBooks**: Verifies Custom keeps the hand-arranged order; title, date added, fraction read, target date and next-page-due sorts honor direction; undated and goal-met books go last either way; ties keep the custom order; and the input list is left untouched.
- **resolveSortPreferences**: Verifies defaults when nothing is saved, each saved sort landing on its own tab, and that rows with an unknown view, field, direction, or a field the tab does not offer fall back to that tab's default without affecting the other tab.

## sort-persistence.test.ts

Tests that each tab's sort is remembered across launches, with the Wails bindings mocked.

- **Restoring on load**: Saved Reading and Finished sorts are applied, defaults stay when nothing is saved or values are unrecognised, and a failure to read the saved sorts still loads books with default sorts.
- **Saving a change**: Changing the Reading or Finished sort shows it at once and saves it under the matching view; a failed save is logged and leaves the new sort on screen.

## active-books.test.ts

Tests for the Reading tab as a whole, with the backend stubbed.

- **Reading tab**: Verifies books follow the saved order, the first book's card shows without a click, moving the shown book keeps its card on screen, marking the shown book complete moves the card to the new top book, clicking another book switches the card, and moving a book saves the order.
- **Reading tab: sorting**: Verifies the list starts in Custom order with no direction arrow, offers the previous sorts plus Next Page Due, re-sorts by the chosen field and direction, puts the book whose next page is due soonest on top, that logging progress which re-sorts the list (e.g. by Next Page Due) keeps the card on the book being logged, and that moving a book while sorted switches back to Custom keeping the on-screen order. The control sits in the header beside Add Book, with no visible "Sort" caption but "Sort" as its name and tooltip.
- **Reading tab: Add Book**: Verifies Add Book creates an "Untitled Book" instead of opening a form, and that it appears at the top, selected, with its title ready to type over.
- **Dropdown** (`dropdown.test.ts`): Verifies the themed dropdown shows the current choice, stays as wide as its longest option whatever is selected, opens a list marking it by weight and color (no checkmark), reports a new choice (but not re-picking the current one), works by keyboard (arrows, Enter, Escape), and closes when clicking elsewhere.

## countdown.test.ts

Tests for the end-of-day countdown math.

- **formatCountdown**: Verifies seconds display as HH:MM:SS, dropping fractions and never going negative.
- **secondsUntilEndOfDay**: Verifies the time left until the reading end hour (local time), and that it is zero once that hour has passed.
- **secondsPerUnitDue**: Verifies the time left is spread over the units still needed for today's goal (pages, whole percent, or blocks of the chosen location step, 100 by default), with nothing due once the goal is met.
- **nextCheckpoint**: Verifies the next mark to reach is one whole step (a page, or the chosen number of locations) past the last step completed since the goal's start, capped at the goal's end, so part of a step doesn't move it; the location step doesn't affect pages or percent; nothing once the goal is met.
- **nextDueDeadline**: Verifies the next checkpoint is due one even-pace interval from now for pages, only the unread part of a step for locations, and that nothing is due once today's goal is met.
- **paceUnitLabel**: Verifies each tracking type phrases one step as an amount for the pace ("1 page", "1%", "100 locations").
- **location step labels**: Verifies the due and pace labels name the chosen step ("250 locations"), in the singular for a step of one.
- **dueUnitLabel**: Verifies each tracking type names its due unit ("page", "1%", "100 locations").

## day-countdown.test.ts

Tests for the countdown row on the book card.

- **DayCountdown**: Verifies it shows the time left until the end of the reading day and until the next unit is due, ticks every second, names the unit for each tracking type, and stops its clock when removed. Once today's goal is met the whole row is replaced by "Goal met", a bar through the current stretch and how many more units (in the book's own unit) would lower tomorrow's goal by one. The next-due deadline counts down in real time beside a live "1 page every …" pace, and a new deadline starts when the old one passes without progress or when progress is logged. It also shows how much is left for today's goal in the book's own unit (pages, locations or percent), switching to Goal met once past it. For locations it counts down to the next checkpoint, every location step (100 by default) from the goal's start: logging less than that keeps the deadline, reaching it starts the next, and a missed one restarts toward the same checkpoint. A different step changes the checkpoint, the labels and the pace, and changing it starts a new countdown.

## calendar.test.ts

Tests for the pure calendar helpers behind the date picker.

- **toISODate / parseISODate**: Verifies local YYYY-MM-DD formatting and parsing (local midnight, never UTC, so the day cannot shift) and that the two round-trip.
- **monthGrid**: Verifies a month always yields six Sunday-first weeks (42 cells), starting on the Sunday on or before the 1st, with adjacent-month days flagged as outside the month, including across year boundaries.
- **addMonths**: Verifies stepping forward and back, year rollover in both directions, and multi-month deltas.
- **groupTargetDates**: Verifies books sharing a target date are grouped by date, and that the excluded book and books with no target date are skipped.

## date-picker.test.ts

Tests for the calendar panel used to choose a book's target date.

- **DatePicker month shown**: Verifies it opens on the chosen date's month (or today's when none is chosen) and shows the Su-Sa weekday header.
- **DatePicker grid**: Verifies 42 day buttons starting on a Sunday with outside-month days flagged, and a full-date accessible label on each.
- **DatePicker navigation**: Verifies the previous/next buttons change the month, including rolling over the year.
- **DatePicker selection**: Verifies clicking any day (including an adjacent-month one) reports its ISO date, and that the chosen day and today are marked.
- **DatePicker marked dates**: Verifies days other books target get the marked class, a "Target for: ..." tooltip and a screen-reader suffix, that unmarked days get none, and that the marker survives on selected or today cells.
- **DatePicker keyboard**: Verifies a single roving tab stop (selected day, else today, else the 1st), arrow/Page/Home/End movement that follows month boundaries and moves DOM focus, Enter/Space selecting, and Escape calling onClose.

## book-card-quick-add.test.ts

Tests for the +1 button on the Reading tab card.

- **BookCard quick-add**: Verifies the +1 is a tile beside the Update and Tracking controls, adds one unit per press, stops at the end of the book (and is disabled there), is disabled while a save is in flight, and is labelled for the book's unit (e.g. "+1%").

## quick-add-feedback.test.ts

Tests for the feedback shown when progress is logged, kept light because pages are often logged in quick bursts.

- **QuickAddTile with Shift** (`quick-add-shift.test.ts`): Verifies the tile shows its Shift step (+25) while Shift is held and +1 once released or when the window loses focus; a Shift-click adds the step, capped at what's left in the book; tiles with no Shift step (pages, percent) ignore Shift; and a long press adds just one. On the card, a Shift-click adds 25 locations on location books (capped at the book's end) and still one page on page books.
- **QuickAddTile -1** (`quick-remove.test.ts`): Verifies the -1 sits under the +1 tile and removes one per press, the running count shows the burst's net change (negative styled as a correction), it does nothing while disabled, and with a Shift step it shows and takes back the step, capped at the progress so far. Also covers the bar marking the slice just removed, numbers dipping on a decrease, and on the card: -1 lowers progress by one, is disabled at zero, a Shift-click -1 on a location book never goes below zero, and both bars and counts animate the decrease.
- **QuickAddTile running count**: Verifies each press adds one unit, a burst of presses shows a single running count ("+3"), the count clears a moment after the last press and restarts at +1, and presses while disabled are not counted.
- **ProgressBar glow on change**: Verifies the slice a bar just gained lights up, a burst grows one highlight that then disappears, and there is no glow on first show or when glowing is off.
- **BumpNumber**: Verifies the number lifts when it rises (it dips when it falls; see `quick-remove.test.ts`) but not when first shown.
- **BookCard +1 feedback**: Verifies that when progress goes up, both the overall and daily bars glow and both counts lift.
- **Daily goal persistence** (`daily-goal-persistence.test.ts`): Verifies a stored goal for today is what state shows after load (not a fresh default from current progress), goals saved for other dates are ignored, a newly created default goal is saved under today's date, setting a goal saves it under today's date, and a failed save keeps the goal in view while reporting an error.
- **Daily goal Start/End boxes** (`daily-goal-persistence.test.ts`): Verifies both boxes step in whole numbers, ignore the decimal-point, comma and exponent keys, put a pasted decimal back to the saved value without saving it, and still save a whole number.

## settings-view.test.ts

Tests for the Settings page, with the backend stubbed.

- **Settings: location step**: Verifies the page shows the saved locations-per-step, saves a new value and applies it app-wide, refuses to save 0, a decimal or an empty box (showing a whole-number error), and ignores the decimal-point, comma and exponent keys.

## stats.test.ts

Tests for the pure chart-data logic behind the Stats page.

- **resolveStatsRange**: Verifies each preset (7 days, 30 days, 90 days, year) spans that many local days ending today inclusive, including across month/year boundaries, that "All time" leaves the start empty for the backend to choose, and that today defaults to the local date.
- **buildOverallSeries**: Verifies the stacked chart gets one dataset per book with a value for every day (0 when idle), same-day sessions are summed, native-unit amounts and unit labels ride along for tooltips, and sessions outside the day list are left out. Measured in pages, it charts each page book's pages per day and leaves out location and percent books.
- **colorForBook**: Verifies neighbouring books get distinct colors and the palette cycles when there are more books than colors.
- **segmentColor**: Verifies the overall chart's bars are one plain color except the hovered day, whose segments take each book's color.
- **formatAmount**: Verifies amounts read "12 pages" with a space but "3%" without one, and fractions show one decimal place.

## stats-view.test.ts

Component tests for the Stats view with the backend and the (canvas-based) chart mocked; the chart stub in `helpers/BarChartStub.svelte` exposes the props it receives.

- **Tiles**: Shows books finished and pages read from the backend.
- **Empty state**: Shows a message and no charts when no reading is logged in the range.
- **Range**: Starts on the last 30 days, offers the last 7 days, re-requests with new from/to when the range changes, and sends an empty start for All time.
- **Charts**: The overall chart gets one percent-of-book dataset per book, drawn as plain daily totals with the per-book breakdown shown only for the hovered day and no legend. A "% of book" / "Pages" toggle switches it to pages read per day for page books only and back, and shows a note instead of a chart when the range has no reading in pages.

## update-banner.test.ts

Tests for the pure rules behind the in-app update banner.

- **bannerFor**: Verifies the text and buttons for each updater state (idle hidden, available, downloading, ready, failed), that a dismissed version stays hidden, that a newer version shows again, and that unknown states show nothing.
- **dismissalAfterNotNow**: Verifies "Not now" remembers only the version currently on offer.

## update-banner-component.test.ts

Tests for the update banner component and its store, with the Wails bindings mocked.

- **UpdateBanner**: Verifies nothing renders when idle, Update calls StartUpdate, Not now hides the banner and persists the version, a dismissed version stays hidden on relaunch, pushed `update:changed` events drive the banner (Restart calls FinishUpdate), Try again retries, and a missing backend leaves the banner hidden.
