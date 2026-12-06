package store

import (
	"fmt"

	"github.com/maxachis/book-tracker/wails/model"
)

// GetSortPreferences returns the saved sort for every tab that has one,
// ordered by tab name. It returns an empty (non-nil) slice when none are saved.
func (s *Store) GetSortPreferences() ([]model.SortPreference, error) {
	rows, err := s.DB.Query(`SELECT view, field, direction FROM sort_preferences ORDER BY view ASC`)
	if err != nil {
		return nil, fmt.Errorf("query sort preferences: %w", err)
	}
	defer rows.Close()
	prefs := []model.SortPreference{}
	for rows.Next() {
		var p model.SortPreference
		if err := rows.Scan(&p.View, &p.Field, &p.Direction); err != nil {
			return nil, fmt.Errorf("scan sort preference: %w", err)
		}
		prefs = append(prefs, p)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate sort preferences: %w", err)
	}
	return prefs, nil
}

// SetSortPreference saves the sort for p.View, replacing any earlier one.
func (s *Store) SetSortPreference(p model.SortPreference) error {
	_, err := s.DB.Exec(
		`INSERT INTO sort_preferences (view, field, direction) VALUES (?, ?, ?)
		 ON CONFLICT(view) DO UPDATE SET field = excluded.field, direction = excluded.direction`,
		p.View, p.Field, p.Direction,
	)
	if err != nil {
		return fmt.Errorf("set sort preference %s: %w", p.View, err)
	}
	return nil
}
