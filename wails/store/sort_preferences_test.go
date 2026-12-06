package store

import (
	"path/filepath"
	"reflect"
	"testing"

	"github.com/maxachis/book-tracker/wails/model"
)

// The frontend iterates the result, so "nothing saved" must be an empty list
// rather than null.
func TestGetSortPreferences_EmptyReturnsNonNilSlice(t *testing.T) {
	s := openMemoryStore(t)
	got, err := s.GetSortPreferences()
	if err != nil {
		t.Fatalf("get: %v", err)
	}
	if got == nil || len(got) != 0 {
		t.Fatalf("want empty non-nil slice, got %#v", got)
	}
}

func TestSetSortPreference(t *testing.T) {
	reading := model.SortPreference{View: model.SortViewReading, Field: model.SortFieldNextDue, Direction: model.SortAscending}
	finished := model.SortPreference{View: model.SortViewFinished, Field: model.SortFieldTitle, Direction: model.SortDescending}
	readingAgain := model.SortPreference{View: model.SortViewReading, Field: model.SortFieldProgress, Direction: model.SortDescending}
	tests := []struct {
		name  string
		saves []model.SortPreference
		want  []model.SortPreference
	}{
		{name: "a saved preference round-trips", saves: []model.SortPreference{reading}, want: []model.SortPreference{reading}},
		{name: "each tab keeps its own preference", saves: []model.SortPreference{reading, finished}, want: []model.SortPreference{finished, reading}},
		{name: "saving a tab again replaces its earlier choice", saves: []model.SortPreference{reading, readingAgain}, want: []model.SortPreference{readingAgain}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			s := openMemoryStore(t)
			for _, p := range tt.saves {
				if err := s.SetSortPreference(p); err != nil {
					t.Fatalf("set %+v: %v", p, err)
				}
			}
			got, err := s.GetSortPreferences()
			if err != nil {
				t.Fatalf("get: %v", err)
			}
			if !reflect.DeepEqual(got, tt.want) {
				t.Fatalf("got %+v, want %+v", got, tt.want)
			}
		})
	}
}

// Remembering the sort across app restarts is the whole point: it must be on
// disk, not just in the connection.
func TestSortPreferences_FileBacked_PersistsAcrossReopen(t *testing.T) {
	path := filepath.Join(t.TempDir(), "book-tracker.db")
	want := model.SortPreference{View: model.SortViewFinished, Field: model.SortFieldTargetDate, Direction: model.SortAscending}

	first, err := Open(path)
	if err != nil {
		t.Fatalf("open: %v", err)
	}
	if err := first.SetSortPreference(want); err != nil {
		t.Fatalf("set: %v", err)
	}
	if err := first.Close(); err != nil {
		t.Fatalf("close: %v", err)
	}

	second, err := Open(path)
	if err != nil {
		t.Fatalf("reopen: %v", err)
	}
	t.Cleanup(func() { _ = second.Close() })
	got, err := second.GetSortPreferences()
	if err != nil {
		t.Fatalf("get: %v", err)
	}
	if !reflect.DeepEqual(got, []model.SortPreference{want}) {
		t.Fatalf("got %+v, want [%+v]", got, want)
	}
}
