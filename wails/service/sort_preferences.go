package service

import (
	"fmt"
	"slices"

	"github.com/maxachis/book-tracker/wails/model"
)

// sortFieldsByView lists the fields each tab's sort menu offers.
var sortFieldsByView = map[string][]string{
	model.SortViewReading: {
		model.SortFieldCustom, model.SortFieldTitle, model.SortFieldCreatedAt,
		model.SortFieldTargetDate, model.SortFieldProgress, model.SortFieldNextDue,
	},
	model.SortViewFinished: {
		model.SortFieldTitle, model.SortFieldCreatedAt,
		model.SortFieldTargetDate, model.SortFieldProgress,
	},
}

// GetSortPreferences returns the saved sort of every tab that has one.
func (s *Service) GetSortPreferences() ([]model.SortPreference, error) {
	return s.Store.GetSortPreferences()
}

// SetSortPreference validates and saves the sort chosen on a tab.
func (s *Service) SetSortPreference(p model.SortPreference) error {
	if err := ValidateSortPreference(p); err != nil {
		return fmt.Errorf("invalid sort preference: %w", err)
	}
	return s.Store.SetSortPreference(p)
}

// ValidateSortPreference checks the view is known, the field is one that view
// can sort by, and the direction is ascending or descending.
func ValidateSortPreference(p model.SortPreference) error {
	fields, ok := sortFieldsByView[p.View]
	if !ok {
		return fmt.Errorf("unknown view %q", p.View)
	}
	if !slices.Contains(fields, p.Field) {
		return fmt.Errorf("field %q is not available on the %s tab", p.Field, p.View)
	}
	if p.Direction != model.SortAscending && p.Direction != model.SortDescending {
		return fmt.Errorf("direction must be %q or %q, got %q", model.SortAscending, model.SortDescending, p.Direction)
	}
	return nil
}
