package store

import (
	"database/sql"
	"fmt"

	"github.com/maxachis/book-tracker/wails/model"
)

// UpsertReadingSession adds delta to the reading_sessions row for (bookID, date),
// creating the row if it doesn't exist yet.
func (s *Store) UpsertReadingSession(bookID, date string, delta int) error {
	_, err := s.DB.Exec(`
		INSERT INTO reading_sessions (book_id, date, progress_delta)
		VALUES (?, ?, ?)
		ON CONFLICT(book_id, date) DO UPDATE SET progress_delta = progress_delta + excluded.progress_delta`,
		bookID, date, delta,
	)
	if err != nil {
		return fmt.Errorf("upsert reading session book=%s date=%s: %w", bookID, date, err)
	}
	return nil
}

// GetDailyReadingSummary returns all book sessions for the given date, joined
// with book metadata for display.
func (s *Store) GetDailyReadingSummary(date string) (model.DailyReadingSummary, error) {
	rows, err := s.DB.Query(`
		SELECT rs.book_id, b.title, rs.progress_delta, b.progress_type
		FROM reading_sessions rs
		JOIN books b ON b.id = rs.book_id
		WHERE rs.date = ?
		ORDER BY rs.progress_delta DESC`,
		date,
	)
	if err != nil {
		return model.DailyReadingSummary{}, fmt.Errorf("query daily summary %s: %w", date, err)
	}
	defer rows.Close()

	out := model.DailyReadingSummary{Date: date, Books: []model.BookSessionSummary{}}
	for rows.Next() {
		var b model.BookSessionSummary
		if err := rows.Scan(&b.BookID, &b.Title, &b.ProgressDelta, &b.ProgressType); err != nil {
			return model.DailyReadingSummary{}, fmt.Errorf("scan session row: %w", err)
		}
		out.Books = append(out.Books, b)
	}
	if err := rows.Err(); err != nil {
		return model.DailyReadingSummary{}, fmt.Errorf("iterate sessions: %w", err)
	}
	return out, nil
}

// ListStatsSessions returns every reading session with from <= date <= to
// (YYYY-MM-DD, inclusive), joined with book metadata and ordered by date then
// title. The result is never nil.
func (s *Store) ListStatsSessions(from, to string) ([]model.StatsSession, error) {
	rows, err := s.DB.Query(`
		SELECT rs.date, rs.book_id, b.title, b.progress_type, rs.progress_delta,
			CASE WHEN b.total_progress > 0
				THEN rs.progress_delta * 100.0 / b.total_progress
				ELSE 0 END
		FROM reading_sessions rs
		JOIN books b ON b.id = rs.book_id
		WHERE rs.date >= ? AND rs.date <= ?
		ORDER BY rs.date, b.title`,
		from, to,
	)
	if err != nil {
		return nil, fmt.Errorf("query stats sessions %s..%s: %w", from, to, err)
	}
	defer rows.Close()

	out := []model.StatsSession{}
	for rows.Next() {
		var ss model.StatsSession
		if err := rows.Scan(&ss.Date, &ss.BookID, &ss.Title, &ss.ProgressType, &ss.ProgressDelta, &ss.PercentOfBook); err != nil {
			return nil, fmt.Errorf("scan stats session: %w", err)
		}
		out = append(out, ss)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate stats sessions: %w", err)
	}
	return out, nil
}

// ListCompletionTimestamps returns the completed_at value (RFC3339 UTC) of
// every completed book, so callers can bucket them by local date.
func (s *Store) ListCompletionTimestamps() ([]string, error) {
	rows, err := s.DB.Query(`SELECT completed_at FROM books WHERE completed_at IS NOT NULL ORDER BY completed_at`)
	if err != nil {
		return nil, fmt.Errorf("query completion timestamps: %w", err)
	}
	defer rows.Close()

	out := []string{}
	for rows.Next() {
		var ts string
		if err := rows.Scan(&ts); err != nil {
			return nil, fmt.Errorf("scan completion timestamp: %w", err)
		}
		out = append(out, ts)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate completion timestamps: %w", err)
	}
	return out, nil
}

// EarliestSessionDate returns the oldest reading_sessions date; ok is false
// when no sessions exist yet.
func (s *Store) EarliestSessionDate() (date string, ok bool, err error) {
	var min sql.NullString
	if err := s.DB.QueryRow(`SELECT MIN(date) FROM reading_sessions`).Scan(&min); err != nil {
		return "", false, fmt.Errorf("query earliest session date: %w", err)
	}
	return min.String, min.Valid, nil
}
