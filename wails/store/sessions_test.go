package store

import (
	"reflect"
	"testing"

	"github.com/maxachis/book-tracker/wails/model"
)

func insertTestBook(t *testing.T, s *Store, id string) {
	t.Helper()
	if err := s.InsertBook(model.Book{
		ID:            id,
		Title:         "Test Book",
		TotalProgress: 300,
		ProgressType:  "page",
		CreatedAt:     "2026-01-01T00:00:00Z",
	}); err != nil {
		t.Fatalf("insert book: %v", err)
	}
}

func TestUpsertReadingSession_InsertsNew(t *testing.T) {
	s, err := Open(":memory:")
	if err != nil {
		t.Fatalf("open: %v", err)
	}
	defer s.Close()

	insertTestBook(t, s, "b1")

	if err := s.UpsertReadingSession("b1", "2026-05-26", 42); err != nil {
		t.Fatalf("upsert: %v", err)
	}

	summary, err := s.GetDailyReadingSummary("2026-05-26")
	if err != nil {
		t.Fatalf("summary: %v", err)
	}
	if len(summary.Books) != 1 {
		t.Fatalf("want 1 book, got %d", len(summary.Books))
	}
	if summary.Books[0].ProgressDelta != 42 {
		t.Fatalf("want delta=42, got %d", summary.Books[0].ProgressDelta)
	}
}

func TestUpsertReadingSession_AccumulatesOnSameDay(t *testing.T) {
	s, err := Open(":memory:")
	if err != nil {
		t.Fatalf("open: %v", err)
	}
	defer s.Close()

	insertTestBook(t, s, "b1")

	if err := s.UpsertReadingSession("b1", "2026-05-26", 10); err != nil {
		t.Fatalf("first upsert: %v", err)
	}
	if err := s.UpsertReadingSession("b1", "2026-05-26", 15); err != nil {
		t.Fatalf("second upsert: %v", err)
	}

	summary, err := s.GetDailyReadingSummary("2026-05-26")
	if err != nil {
		t.Fatalf("summary: %v", err)
	}
	if summary.Books[0].ProgressDelta != 25 {
		t.Fatalf("want delta=25, got %d", summary.Books[0].ProgressDelta)
	}
}

func TestUpsertReadingSession_SeparateDaysAreIndependent(t *testing.T) {
	s, err := Open(":memory:")
	if err != nil {
		t.Fatalf("open: %v", err)
	}
	defer s.Close()

	insertTestBook(t, s, "b1")

	if err := s.UpsertReadingSession("b1", "2026-05-25", 20); err != nil {
		t.Fatalf("day1: %v", err)
	}
	if err := s.UpsertReadingSession("b1", "2026-05-26", 30); err != nil {
		t.Fatalf("day2: %v", err)
	}

	day1, err := s.GetDailyReadingSummary("2026-05-25")
	if err != nil {
		t.Fatalf("day1 summary: %v", err)
	}
	day2, err := s.GetDailyReadingSummary("2026-05-26")
	if err != nil {
		t.Fatalf("day2 summary: %v", err)
	}
	if day1.Books[0].ProgressDelta != 20 {
		t.Fatalf("day1 want 20, got %d", day1.Books[0].ProgressDelta)
	}
	if day2.Books[0].ProgressDelta != 30 {
		t.Fatalf("day2 want 30, got %d", day2.Books[0].ProgressDelta)
	}
}

func TestGetDailyReadingSummary_EmptyDay(t *testing.T) {
	s, err := Open(":memory:")
	if err != nil {
		t.Fatalf("open: %v", err)
	}
	defer s.Close()

	summary, err := s.GetDailyReadingSummary("2026-05-26")
	if err != nil {
		t.Fatalf("summary: %v", err)
	}
	if len(summary.Books) != 0 {
		t.Fatalf("want empty, got %d books", len(summary.Books))
	}
	if summary.Date != "2026-05-26" {
		t.Fatalf("want date=2026-05-26, got %q", summary.Date)
	}
}

func TestGetDailyReadingSummary_IncludesBookTitle(t *testing.T) {
	s, err := Open(":memory:")
	if err != nil {
		t.Fatalf("open: %v", err)
	}
	defer s.Close()

	if err := s.InsertBook(model.Book{
		ID:            "b1",
		Title:         "Dune",
		TotalProgress: 500,
		ProgressType:  "page",
		CreatedAt:     "2026-01-01T00:00:00Z",
	}); err != nil {
		t.Fatalf("insert: %v", err)
	}

	if err := s.UpsertReadingSession("b1", "2026-05-26", 50); err != nil {
		t.Fatalf("upsert: %v", err)
	}

	summary, err := s.GetDailyReadingSummary("2026-05-26")
	if err != nil {
		t.Fatalf("summary: %v", err)
	}
	if summary.Books[0].Title != "Dune" {
		t.Fatalf("want title=Dune, got %q", summary.Books[0].Title)
	}
	if summary.Books[0].ProgressType != "page" {
		t.Fatalf("want progress_type=page, got %q", summary.Books[0].ProgressType)
	}
}

func TestGetDailyReadingSummary_MultipleBooks(t *testing.T) {
	s, err := Open(":memory:")
	if err != nil {
		t.Fatalf("open: %v", err)
	}
	defer s.Close()

	insertTestBook(t, s, "b1")
	if err := s.InsertBook(model.Book{
		ID: "b2", Title: "Other", TotalProgress: 200, ProgressType: "location", CreatedAt: "2026-01-01T00:00:00Z",
	}); err != nil {
		t.Fatalf("insert b2: %v", err)
	}

	if err := s.UpsertReadingSession("b1", "2026-05-26", 10); err != nil {
		t.Fatalf("b1 upsert: %v", err)
	}
	if err := s.UpsertReadingSession("b2", "2026-05-26", 20); err != nil {
		t.Fatalf("b2 upsert: %v", err)
	}

	summary, err := s.GetDailyReadingSummary("2026-05-26")
	if err != nil {
		t.Fatalf("summary: %v", err)
	}
	if len(summary.Books) != 2 {
		t.Fatalf("want 2 books, got %d", len(summary.Books))
	}
}

func TestUpsertReadingSession_FileBacked(t *testing.T) {
	s, err := Open(t.TempDir() + "/test.db")
	if err != nil {
		t.Fatalf("open: %v", err)
	}
	defer s.Close()

	insertTestBook(t, s, "b1")
	if err := s.UpsertReadingSession("b1", "2026-05-26", 99); err != nil {
		t.Fatalf("upsert: %v", err)
	}
	summary, err := s.GetDailyReadingSummary("2026-05-26")
	if err != nil {
		t.Fatalf("summary: %v", err)
	}
	if summary.Books[0].ProgressDelta != 99 {
		t.Fatalf("want 99, got %d", summary.Books[0].ProgressDelta)
	}
}

func insertStatsBook(t *testing.T, s *Store, id, title, progressType string, total int) {
	t.Helper()
	if err := s.InsertBook(model.Book{
		ID: id, Title: title, TotalProgress: total, ProgressType: progressType, CreatedAt: "2026-01-01T00:00:00Z",
	}); err != nil {
		t.Fatalf("insert book: %v", err)
	}
}

// The stats page needs sessions inside the range (inclusive at both ends),
// ordered by date then title, carrying each book's title, unit and share of the book read.
func TestListStatsSessions(t *testing.T) {
	s, err := Open(":memory:")
	if err != nil {
		t.Fatalf("open: %v", err)
	}
	defer s.Close()
	insertStatsBook(t, s, "a", "Alpha", "page", 200)
	insertStatsBook(t, s, "b", "Beta", "percentage", 100)
	insertStatsBook(t, s, "z", "Zero", "location", 0)
	for _, r := range []struct {
		id, date string
		delta    int
	}{
		{"b", "2026-03-02", 10}, {"a", "2026-03-02", 50}, {"a", "2026-03-01", 20},
		{"a", "2026-03-03", 5}, {"a", "2026-02-28", 99}, {"a", "2026-03-04", 99},
		{"z", "2026-03-03", 7},
	} {
		if err := s.UpsertReadingSession(r.id, r.date, r.delta); err != nil {
			t.Fatalf("upsert: %v", err)
		}
	}

	t.Run("filters inclusively and orders by date then title", func(t *testing.T) {
		got, err := s.ListStatsSessions("2026-03-01", "2026-03-03")
		if err != nil {
			t.Fatalf("list: %v", err)
		}
		want := []model.StatsSession{
			{Date: "2026-03-01", BookID: "a", Title: "Alpha", ProgressType: "page", ProgressDelta: 20, PercentOfBook: 10},
			{Date: "2026-03-02", BookID: "a", Title: "Alpha", ProgressType: "page", ProgressDelta: 50, PercentOfBook: 25},
			{Date: "2026-03-02", BookID: "b", Title: "Beta", ProgressType: "percentage", ProgressDelta: 10, PercentOfBook: 10},
			{Date: "2026-03-03", BookID: "a", Title: "Alpha", ProgressType: "page", ProgressDelta: 5, PercentOfBook: 2.5},
			{Date: "2026-03-03", BookID: "z", Title: "Zero", ProgressType: "location", ProgressDelta: 7, PercentOfBook: 0},
		}
		if !reflect.DeepEqual(got, want) {
			t.Fatalf("got %+v\nwant %+v", got, want)
		}
	})

	t.Run("empty range returns non-nil empty slice", func(t *testing.T) {
		got, err := s.ListStatsSessions("2030-01-01", "2030-01-02")
		if err != nil {
			t.Fatalf("list: %v", err)
		}
		if got == nil || len(got) != 0 {
			t.Fatalf("want empty non-nil slice, got %#v", got)
		}
	})
}

// Finished-book counting converts completed_at to local dates in Go, so the
// store must expose the raw timestamps of completed books only.
func TestListCompletionTimestamps(t *testing.T) {
	s, err := Open(":memory:")
	if err != nil {
		t.Fatalf("open: %v", err)
	}
	defer s.Close()
	insertStatsBook(t, s, "a", "Alpha", "page", 100)
	insertStatsBook(t, s, "b", "Beta", "page", 100)
	done := "2026-03-02T12:00:00Z"
	b, err := s.GetBook("a")
	if err != nil {
		t.Fatal(err)
	}
	b.CompletedAt = &done
	if err := s.UpdateBook(b); err != nil {
		t.Fatal(err)
	}

	got, err := s.ListCompletionTimestamps()
	if err != nil {
		t.Fatalf("list: %v", err)
	}
	if !reflect.DeepEqual(got, []string{done}) {
		t.Fatalf("got %v, want only the completed book's timestamp", got)
	}
}

// With no explicit start date the stats page begins at the first logged
// reading day; an empty history must be reported as "none", not an error.
func TestEarliestSessionDate(t *testing.T) {
	s, err := Open(":memory:")
	if err != nil {
		t.Fatalf("open: %v", err)
	}
	defer s.Close()
	insertStatsBook(t, s, "a", "Alpha", "page", 100)

	date, ok, err := s.EarliestSessionDate()
	if err != nil || ok || date != "" {
		t.Fatalf("empty history: got (%q, %v, %v), want (\"\", false, nil)", date, ok, err)
	}

	for _, d := range []string{"2026-03-05", "2026-01-09", "2026-02-01"} {
		if err := s.UpsertReadingSession("a", d, 1); err != nil {
			t.Fatal(err)
		}
	}
	date, ok, err = s.EarliestSessionDate()
	if err != nil || !ok || date != "2026-01-09" {
		t.Fatalf("got (%q, %v, %v), want (2026-01-09, true, nil)", date, ok, err)
	}
}
