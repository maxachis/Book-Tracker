package service

import (
	"fmt"
	"time"

	"github.com/maxachis/book-tracker/wails/model"
)

// GetReadingStats assembles the Stats page data for the inclusive local-date
// range from..to (YYYY-MM-DD). A blank `to` means today; a blank `from` means
// the configured stats start date, else the first logged reading day, else `to`.
func (s *Service) GetReadingStats(from, to string) (model.ReadingStats, error) {
	if to == "" {
		to = time.Now().Local().Format(dateLayout)
	}
	if from == "" {
		resolved, err := s.defaultStatsStart(to)
		if err != nil {
			return model.ReadingStats{}, err
		}
		from = resolved
	}
	start, end, err := parseStatsRange(from, to)
	if err != nil {
		return model.ReadingStats{}, err
	}

	sessions, err := s.Store.ListStatsSessions(from, to)
	if err != nil {
		return model.ReadingStats{}, err
	}
	finished, err := s.countBooksFinished(start, end)
	if err != nil {
		return model.ReadingStats{}, err
	}

	return model.ReadingStats{
		From:          from,
		To:            to,
		Days:          datesBetween(start, end),
		Sessions:      sessions,
		PagesRead:     sumPagesRead(sessions),
		BooksFinished: finished,
	}, nil
}

// defaultStatsStart picks the range start when the caller gave none.
func (s *Service) defaultStatsStart(fallback string) (string, error) {
	settings, err := s.GetSettings()
	if err != nil {
		return "", fmt.Errorf("resolve stats start: %w", err)
	}
	if settings.StatsStartDate != nil && *settings.StatsStartDate != "" {
		return *settings.StatsStartDate, nil
	}
	earliest, ok, err := s.Store.EarliestSessionDate()
	if err != nil {
		return "", fmt.Errorf("resolve stats start: %w", err)
	}
	if ok {
		return earliest, nil
	}
	return fallback, nil
}

func parseStatsRange(from, to string) (start, end time.Time, err error) {
	if err := validateDate(from); err != nil {
		return time.Time{}, time.Time{}, err
	}
	if err := validateDate(to); err != nil {
		return time.Time{}, time.Time{}, err
	}
	// Both parse: validateDate just checked them.
	start, _ = time.Parse(dateLayout, from)
	end, _ = time.Parse(dateLayout, to)
	if start.After(end) {
		return time.Time{}, time.Time{}, fmt.Errorf("stats range: from %s is after to %s", from, to)
	}
	return start, end, nil
}

// datesBetween lists every calendar date from start to end inclusive.
func datesBetween(start, end time.Time) []string {
	days := []string{}
	for d := start; !d.After(end); d = d.AddDate(0, 0, 1) {
		days = append(days, d.Format(dateLayout))
	}
	return days
}

func sumPagesRead(sessions []model.StatsSession) int {
	total := 0
	for _, ss := range sessions {
		if ss.ProgressType == string(model.ProgressPage) {
			total += ss.ProgressDelta
		}
	}
	return total
}

// countBooksFinished counts books whose completed_at, read as a local date,
// falls within start..end inclusive.
func (s *Service) countBooksFinished(start, end time.Time) (int, error) {
	stamps, err := s.Store.ListCompletionTimestamps()
	if err != nil {
		return 0, err
	}
	count := 0
	for _, stamp := range stamps {
		completed, err := time.Parse(time.RFC3339, stamp)
		if err != nil {
			return 0, fmt.Errorf("parse completed_at %q: %w", stamp, err)
		}
		// Compare as calendar dates in UTC so only the local Y-M-D matters.
		// Can't fail: the string was just produced with this same layout.
		local, _ := time.Parse(dateLayout, completed.Local().Format(dateLayout))
		if !local.Before(start) && !local.After(end) {
			count++
		}
	}
	return count, nil
}
