package service

import (
	"reflect"
	"testing"
	"time"

	"github.com/maxachis/book-tracker/wails/model"
)

// localNoonRFC3339 builds a completed_at stamp for noon local time on date,
// so the local calendar day is the same regardless of the machine's timezone.
func localNoonRFC3339(t *testing.T, date string) string {
	t.Helper()
	d, err := time.ParseInLocation(dateLayout, date, time.Local)
	if err != nil {
		t.Fatalf("parse %q: %v", date, err)
	}
	return d.Add(12 * time.Hour).UTC().Format(time.RFC3339)
}

type statsSeed struct {
	title, progressType string
	total               int
	sessions            map[string]int // date -> delta
	completedOn         string         // local date; "" = not completed
}

func seedStats(t *testing.T, svc *Service, seeds []statsSeed) {
	t.Helper()
	for _, sd := range seeds {
		b, err := svc.CreateBook(model.CreateBookRequest{Title: sd.title, TotalProgress: sd.total, ProgressType: sd.progressType})
		if err != nil {
			t.Fatalf("create %s: %v", sd.title, err)
		}
		for date, delta := range sd.sessions {
			if err := svc.Store.UpsertReadingSession(b.ID, date, delta); err != nil {
				t.Fatalf("session: %v", err)
			}
		}
		if sd.completedOn != "" {
			ts := localNoonRFC3339(t, sd.completedOn)
			b.CompletedAt = &ts
			if err := svc.Store.UpdateBook(b); err != nil {
				t.Fatalf("complete: %v", err)
			}
		}
	}
}

// The stats page must show exactly the requested days and sessions, count
// pages only for page-type books, and count books finished by local date.
func TestGetReadingStats_Aggregates(t *testing.T) {
	svc := newTestService(t)
	seedStats(t, svc, []statsSeed{
		{title: "Beta", progressType: "page", total: 200, completedOn: "2026-03-03",
			sessions: map[string]int{"2026-03-01": 20, "2026-03-03": 30, "2026-02-27": 500}},
		{title: "Alpha", progressType: "location", total: 1000, completedOn: "2026-04-10",
			sessions: map[string]int{"2026-03-01": 100}},
		{title: "Gamma", progressType: "page", total: 100, completedOn: "2026-02-27"},
	})

	got, err := svc.GetReadingStats("2026-03-01", "2026-03-03")
	if err != nil {
		t.Fatalf("GetReadingStats: %v", err)
	}
	if got.From != "2026-03-01" || got.To != "2026-03-03" {
		t.Fatalf("range = %s..%s", got.From, got.To)
	}
	if want := []string{"2026-03-01", "2026-03-02", "2026-03-03"}; !reflect.DeepEqual(got.Days, want) {
		t.Fatalf("days = %v, want %v", got.Days, want)
	}
	var order []string
	for _, s := range got.Sessions {
		order = append(order, s.Date+" "+s.Title)
	}
	if want := []string{"2026-03-01 Alpha", "2026-03-01 Beta", "2026-03-03 Beta"}; !reflect.DeepEqual(order, want) {
		t.Fatalf("session order = %v, want %v", order, want)
	}
	if got.Sessions[0].PercentOfBook != 10 {
		t.Fatalf("percent = %v, want 10", got.Sessions[0].PercentOfBook)
	}
	if got.PagesRead != 50 {
		t.Fatalf("PagesRead = %d, want 50 (page-type only, in range)", got.PagesRead)
	}
	if got.BooksFinished != 1 {
		t.Fatalf("BooksFinished = %d, want 1 (only Beta finished inside range)", got.BooksFinished)
	}
}

// Range ends are inclusive for finished books: completion on the first and
// last day both count.
func TestGetReadingStats_BooksFinishedInclusiveBounds(t *testing.T) {
	svc := newTestService(t)
	seedStats(t, svc, []statsSeed{
		{title: "A", progressType: "page", total: 10, completedOn: "2026-03-01"},
		{title: "B", progressType: "page", total: 10, completedOn: "2026-03-05"},
		{title: "C", progressType: "page", total: 10, completedOn: "2026-03-06"},
		{title: "D", progressType: "page", total: 10, completedOn: "2026-02-28"},
	})
	got, err := svc.GetReadingStats("2026-03-01", "2026-03-05")
	if err != nil {
		t.Fatal(err)
	}
	if got.BooksFinished != 2 {
		t.Fatalf("BooksFinished = %d, want 2", got.BooksFinished)
	}
}

// An empty range must serialize as [] (not null) so the frontend can iterate it.
func TestGetReadingStats_EmptyHistoryHasNonNilSlices(t *testing.T) {
	svc := newTestService(t)
	got, err := svc.GetReadingStats("2026-03-01", "2026-03-01")
	if err != nil {
		t.Fatal(err)
	}
	if got.Sessions == nil || got.Days == nil {
		t.Fatalf("want non-nil slices, got sessions=%#v days=%#v", got.Sessions, got.Days)
	}
	if len(got.Days) != 1 || got.PagesRead != 0 || got.BooksFinished != 0 {
		t.Fatalf("unexpected: %+v", got)
	}
}

// Blank bounds resolve to sensible defaults: to = today, from = the
// configured stats start date, else the first logged day, else to.
func TestGetReadingStats_ResolvesDefaults(t *testing.T) {
	today := time.Now().Local().Format(dateLayout)
	tests := []struct {
		name         string
		startSetting string
		sessionDates []string
		from, to     string
		wantFrom     string
		wantTo       string
	}{
		{name: "to defaults to today", from: "2026-03-01", wantFrom: "2026-03-01", wantTo: today},
		{name: "from defaults to stats start date", startSetting: "2026-02-01", sessionDates: []string{"2026-01-05"}, to: "2026-03-01", wantFrom: "2026-02-01", wantTo: "2026-03-01"},
		{name: "from falls back to earliest session", sessionDates: []string{"2026-02-10", "2026-01-05"}, to: "2026-03-01", wantFrom: "2026-01-05", wantTo: "2026-03-01"},
		{name: "from falls back to to when no data", to: "2026-03-01", wantFrom: "2026-03-01", wantTo: "2026-03-01"},
		{name: "explicit from beats settings", startSetting: "2026-02-01", from: "2026-02-20", to: "2026-03-01", wantFrom: "2026-02-20", wantTo: "2026-03-01"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			svc := newTestService(t)
			if tt.startSetting != "" {
				if _, err := svc.UpdateSettings(model.UpdateSettingsRequest{StatsStartDate: &tt.startSetting}); err != nil {
					t.Fatalf("settings: %v", err)
				}
			}
			sessions := map[string]int{}
			for _, d := range tt.sessionDates {
				sessions[d] = 5
			}
			seedStats(t, svc, []statsSeed{{title: "A", progressType: "page", total: 100, sessions: sessions}})

			got, err := svc.GetReadingStats(tt.from, tt.to)
			if err != nil {
				t.Fatalf("GetReadingStats: %v", err)
			}
			if got.From != tt.wantFrom || got.To != tt.wantTo {
				t.Fatalf("range = %s..%s, want %s..%s", got.From, got.To, tt.wantFrom, tt.wantTo)
			}
		})
	}
}

// Bad input must be rejected rather than silently producing a wrong range.
func TestGetReadingStats_Validation(t *testing.T) {
	tests := []struct {
		name     string
		from, to string
	}{
		{name: "malformed from", from: "03/01/2026", to: "2026-03-02"},
		{name: "malformed to", from: "2026-03-01", to: "tomorrow"},
		{name: "from after to", from: "2026-03-05", to: "2026-03-01"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			svc := newTestService(t)
			if _, err := svc.GetReadingStats(tt.from, tt.to); err == nil {
				t.Fatal("want error, got nil")
			}
		})
	}
}
