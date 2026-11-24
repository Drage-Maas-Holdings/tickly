-- Each file runs once, in name order, in its own transaction. Never edit one that a
-- deployed database has run. Add the next number instead.
CREATE TABLE items (
    id INTEGER PRIMARY KEY,
    name TEXT NOT NULL CHECK (length(name) BETWEEN 1 AND 200),
    created_at TEXT NOT NULL
) STRICT;
