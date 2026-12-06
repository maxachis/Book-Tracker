package model

// Tabs whose sort the reader's choice is remembered for.
const (
	SortViewReading  = "reading"
	SortViewFinished = "finished"
)

// Fields a tab can be sorted by.
const (
	SortFieldCustom     = "custom"
	SortFieldTitle      = "title"
	SortFieldCreatedAt  = "created_at"
	SortFieldTargetDate = "target_date"
	SortFieldProgress   = "progress"
	SortFieldNextDue    = "next_due"
)

// Directions a sort can run in.
const (
	SortAscending  = "asc"
	SortDescending = "desc"
)

// SortPreference is the sort a reader last chose on one tab, so it can be
// restored when the app starts again.
type SortPreference struct {
	View      string `json:"view"`
	Field     string `json:"field"`
	Direction string `json:"direction"`
}
