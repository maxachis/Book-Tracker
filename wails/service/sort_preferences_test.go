package service

import (
	"strings"
	"testing"

	"github.com/maxachis/book-tracker/wails/model"
)

// A bad view, field or direction must never reach the database, and each
// tab only accepts the fields its sort menu offers.
func TestSetSortPreference_Validation(t *testing.T) {
	tests := []struct {
		name    string
		pref    model.SortPreference
		wantErr string // empty means accepted
	}{
		{name: "reading accepts custom", pref: model.SortPreference{View: "reading", Field: "custom", Direction: "asc"}},
		{name: "reading accepts next_due", pref: model.SortPreference{View: "reading", Field: "next_due", Direction: "desc"}},
		{name: "reading accepts title", pref: model.SortPreference{View: "reading", Field: "title", Direction: "asc"}},
		{name: "reading accepts created_at", pref: model.SortPreference{View: "reading", Field: "created_at", Direction: "asc"}},
		{name: "reading accepts target_date", pref: model.SortPreference{View: "reading", Field: "target_date", Direction: "asc"}},
		{name: "reading accepts progress", pref: model.SortPreference{View: "reading", Field: "progress", Direction: "asc"}},
		{name: "finished accepts created_at", pref: model.SortPreference{View: "finished", Field: "created_at", Direction: "desc"}},
		{name: "finished accepts progress", pref: model.SortPreference{View: "finished", Field: "progress", Direction: "asc"}},
		{name: "finished rejects custom", pref: model.SortPreference{View: "finished", Field: "custom", Direction: "asc"}, wantErr: "field"},
		{name: "finished rejects next_due", pref: model.SortPreference{View: "finished", Field: "next_due", Direction: "asc"}, wantErr: "field"},
		{name: "unknown view", pref: model.SortPreference{View: "stats", Field: "title", Direction: "asc"}, wantErr: "view"},
		{name: "empty view", pref: model.SortPreference{Field: "title", Direction: "asc"}, wantErr: "view"},
		{name: "unknown field", pref: model.SortPreference{View: "reading", Field: "author", Direction: "asc"}, wantErr: "field"},
		{name: "unknown direction", pref: model.SortPreference{View: "reading", Field: "title", Direction: "up"}, wantErr: "direction"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			svc := newTestService(t)
			err := svc.SetSortPreference(tt.pref)
			if tt.wantErr == "" {
				if err != nil {
					t.Fatalf("unexpected error: %v", err)
				}
				got, gerr := svc.GetSortPreferences()
				if gerr != nil || len(got) != 1 || got[0] != tt.pref {
					t.Fatalf("not saved: %+v, %v", got, gerr)
				}
				return
			}
			if err == nil || !strings.Contains(err.Error(), tt.wantErr) {
				t.Fatalf("want error containing %q, got %v", tt.wantErr, err)
			}
			got, _ := svc.GetSortPreferences()
			if len(got) != 0 {
				t.Fatalf("rejected preference was saved: %+v", got)
			}
		})
	}
}
