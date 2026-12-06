-- Migration 1: books table
CREATE TABLE IF NOT EXISTS books (
    id TEXT PRIMARY KEY,
    title TEXT NOT NULL,
    author TEXT,
    current_progress INTEGER NOT NULL DEFAULT 0,
    total_progress INTEGER NOT NULL,
    progress_type TEXT NOT NULL CHECK(progress_type IN ('page', 'location', 'percentage')),
    target_date TEXT,
    completed_at TEXT,
    created_at TEXT NOT NULL
);

-- Migration 2: user_settings table
CREATE TABLE IF NOT EXISTS user_settings (
    id INTEGER PRIMARY KEY CHECK(id = 1),
    reading_start_hour INTEGER NOT NULL DEFAULT 8,
    reading_end_hour INTEGER NOT NULL DEFAULT 22,
    stats_start_date TEXT
);

-- Migration 3: seed default settings
INSERT OR IGNORE INTO user_settings (id, reading_start_hour, reading_end_hour)
VALUES (1, 8, 22);

-- Migration 4: reading sessions (one row per book per day)
CREATE TABLE IF NOT EXISTS reading_sessions (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    book_id TEXT NOT NULL REFERENCES books(id) ON DELETE CASCADE,
    date TEXT NOT NULL,
    progress_delta INTEGER NOT NULL DEFAULT 0,
    UNIQUE(book_id, date)
);

-- Migration 5: user-defined display order for books
CREATE TABLE IF NOT EXISTS book_order (
    book_id TEXT PRIMARY KEY REFERENCES books(id) ON DELETE CASCADE,
    position INTEGER NOT NULL
);

-- Migration 6: per-book daily reading goal, one row per book per local date
CREATE TABLE IF NOT EXISTS daily_goals (
    book_id TEXT NOT NULL REFERENCES books(id) ON DELETE CASCADE,
    date TEXT NOT NULL,
    start_progress INTEGER NOT NULL,
    end_progress INTEGER NOT NULL,
    PRIMARY KEY (book_id, date)
);

-- Migration 7: last sort chosen on each tab (reading, finished)
CREATE TABLE IF NOT EXISTS sort_preferences (
    view TEXT PRIMARY KEY,
    field TEXT NOT NULL,
    direction TEXT NOT NULL
);
