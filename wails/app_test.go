package main

import (
	"path/filepath"
	"testing"

	"github.com/maxachis/book-tracker/wails/model"
	"github.com/maxachis/book-tracker/wails/service"
	"github.com/maxachis/book-tracker/wails/store"
)

// The Stats page calls GetReadingStats over IPC; it must return the range's
// sessions from both an in-memory and a real file-backed database.
func TestApp_GetReadingStats(t *testing.T) {
	tests := []struct {
		name string
		dsn  func(t *testing.T) string
	}{
		{name: "in-memory db", dsn: func(*testing.T) string { return ":memory:" }},
		{name: "file-backed db", dsn: func(t *testing.T) string { return filepath.Join(t.TempDir(), "book-tracker.db") }},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			st, err := store.Open(tt.dsn(t))
			if err != nil {
				t.Fatalf("open store: %v", err)
			}
			t.Cleanup(func() { _ = st.Close() })
			app := NewApp(service.New(st))

			book, err := app.CreateBook(model.CreateBookRequest{Title: "Dune", TotalProgress: 400, ProgressType: "page"})
			if err != nil {
				t.Fatalf("create book: %v", err)
			}
			if err := st.UpsertReadingSession(book.ID, "2026-03-02", 40); err != nil {
				t.Fatalf("session: %v", err)
			}

			got, err := app.GetReadingStats("2026-03-01", "2026-03-03")
			if err != nil {
				t.Fatalf("GetReadingStats: %v", err)
			}
			if len(got.Days) != 3 || len(got.Sessions) != 1 || got.PagesRead != 40 || got.Sessions[0].PercentOfBook != 10 {
				t.Fatalf("unexpected stats: %+v", got)
			}
		})
	}
}

// The saved tab sorts travel over IPC; a choice must be handed back by an
// in-memory db, and by a file-backed one even after the app "restarts"
// (store closed and reopened), and a bad choice must be refused.
func TestApp_SortPreferences(t *testing.T) {
	want := model.SortPreference{View: model.SortViewReading, Field: model.SortFieldNextDue, Direction: model.SortDescending}

	t.Run("in-memory db round-trips and rejects invalid choices", func(t *testing.T) {
		st, err := store.Open(":memory:")
		if err != nil {
			t.Fatalf("open store: %v", err)
		}
		t.Cleanup(func() { _ = st.Close() })
		app := NewApp(service.New(st))

		if err := app.SetSortPreference(want); err != nil {
			t.Fatalf("SetSortPreference: %v", err)
		}
		got, err := app.GetSortPreferences()
		if err != nil || len(got) != 1 || got[0] != want {
			t.Fatalf("got %+v, %v; want [%+v]", got, err, want)
		}
		bad := model.SortPreference{View: model.SortViewFinished, Field: model.SortFieldCustom, Direction: model.SortAscending}
		if err := app.SetSortPreference(bad); err == nil {
			t.Fatal("expected an invalid preference to be rejected")
		}
	})

	t.Run("file-backed db keeps the preference across a restart", func(t *testing.T) {
		path := filepath.Join(t.TempDir(), "book-tracker.db")
		first, err := store.Open(path)
		if err != nil {
			t.Fatalf("open store: %v", err)
		}
		if err := NewApp(service.New(first)).SetSortPreference(want); err != nil {
			t.Fatalf("SetSortPreference: %v", err)
		}
		if err := first.Close(); err != nil {
			t.Fatalf("close store: %v", err)
		}

		second, err := store.Open(path)
		if err != nil {
			t.Fatalf("reopen store: %v", err)
		}
		t.Cleanup(func() { _ = second.Close() })
		got, err := NewApp(service.New(second)).GetSortPreferences()
		if err != nil || len(got) != 1 || got[0] != want {
			t.Fatalf("after restart got %+v, %v; want [%+v]", got, err, want)
		}
	})
}
