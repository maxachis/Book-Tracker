package model

// StatsSession is one book's reading on one local day.
type StatsSession struct {
	Date          string  `json:"date"` // YYYY-MM-DD
	BookID        string  `json:"book_id"`
	Title         string  `json:"title"`
	ProgressType  string  `json:"progress_type"`
	ProgressDelta int     `json:"progress_delta"`  // in the book's own unit
	PercentOfBook float64 `json:"percent_of_book"` // delta / total_progress * 100; 0 if total is 0
}

// ReadingStats is the data behind the Stats page for one date range.
type ReadingStats struct {
	From          string         `json:"from"`           // resolved range start, YYYY-MM-DD
	To            string         `json:"to"`             // resolved range end, YYYY-MM-DD
	Days          []string       `json:"days"`           // every date From..To inclusive, ascending
	Sessions      []StatsSession `json:"sessions"`       // sessions with From <= date <= To, ordered by date then title; never nil
	PagesRead     int            `json:"pages_read"`     // sum of ProgressDelta over page-type sessions in range
	BooksFinished int            `json:"books_finished"` // books whose completed_at, converted to local date, is in range
}
