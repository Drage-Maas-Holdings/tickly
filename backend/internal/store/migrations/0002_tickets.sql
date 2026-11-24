-- Tickets replace the sample items. A migration that has run is never edited, so this file
-- drops the old table and seeds the categories, teams, priorities and staff users. Times are
-- RFC 3339 text in UTC.
DROP TABLE items;

CREATE TABLE teams (
    id INTEGER PRIMARY KEY,
    name TEXT NOT NULL UNIQUE CHECK (length(name) BETWEEN 1 AND 100)
) STRICT;

CREATE TABLE categories (
    key TEXT PRIMARY KEY,
    name TEXT NOT NULL CHECK (length(name) BETWEEN 1 AND 100),
    team_id INTEGER NOT NULL REFERENCES teams(id)
) STRICT;

CREATE TABLE priorities (
    key TEXT PRIMARY KEY,
    name TEXT NOT NULL CHECK (length(name) BETWEEN 1 AND 100)
) STRICT;

CREATE TABLE staff_users (
    id INTEGER PRIMARY KEY,
    name TEXT NOT NULL CHECK (length(name) BETWEEN 1 AND 200)
) STRICT;

-- requester_id has no foreign key until sign-in adds a users table.
CREATE TABLE tickets (
    id INTEGER PRIMARY KEY,
    requester_id INTEGER NOT NULL,
    subject TEXT NOT NULL CHECK (length(subject) BETWEEN 1 AND 200),
    description TEXT NOT NULL CHECK (length(description) <= 5000),
    category TEXT NOT NULL REFERENCES categories(key),
    priority TEXT NOT NULL REFERENCES priorities(key),
    status TEXT NOT NULL CHECK (status IN ('submitted', 'triaged', 'assigned', 'in_progress', 'resolved', 'closed')),
    team_id INTEGER NOT NULL REFERENCES teams(id),
    assignee_id INTEGER REFERENCES staff_users(id),
    resolution_note TEXT,
    created_at TEXT NOT NULL
) STRICT;

-- History is append-only.
CREATE TABLE ticket_events (
    ticket_id INTEGER NOT NULL REFERENCES tickets(id),
    status TEXT NOT NULL CHECK (status IN ('submitted', 'triaged', 'assigned', 'in_progress', 'resolved', 'closed')),
    at TEXT NOT NULL
) STRICT;

INSERT INTO teams (id, name) VALUES
    (1, 'Service desk'),
    (2, 'Field support'),
    (3, 'Applications');

INSERT INTO categories (key, name, team_id) VALUES
    ('access', 'Access', 1),
    ('hardware', 'Hardware', 2),
    ('software', 'Software', 3),
    ('other', 'Other', 1);

INSERT INTO priorities (key, name) VALUES
    ('low', 'Low'),
    ('medium', 'Medium'),
    ('high', 'High');

INSERT INTO staff_users (id, name) VALUES (1, 'Demo staff');
