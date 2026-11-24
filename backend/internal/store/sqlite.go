package store

import (
	"context"
	"database/sql"
	"embed"
	"errors"
	"fmt"
	"io/fs"
	"net/url"
	"strings"
	"time"

	_ "modernc.org/sqlite" // the "sqlite" driver, pure Go, so the image stays static
)

//go:embed migrations/*.sql
var migrations embed.FS

// The settings every connection gets. "SQLite in WAL mode" in the mobile-stack skill's
// reference gives the reason for each, and make check-stack fails when one is missing.
var pragmas = []string{
	"busy_timeout(5000)",
	"journal_mode(WAL)",
	"synchronous(NORMAL)",
	"foreign_keys(1)",
	"temp_store(MEMORY)",
}

// SQLite keeps the data in one SQLite file in WAL mode. Writes go through a pool of one
// connection, so they queue in Go instead of failing with "database is locked", and every
// write transaction takes the lock when it begins. Reads use their own pool and run while
// a write is in progress.
type SQLite struct {
	write *sql.DB
	read  *sql.DB
	now   func() time.Time
}

// NewSQLite opens the database at path, creating it if needed, and runs the migrations it
// has not run yet. Close it when the server stops.
func NewSQLite(ctx context.Context, path string) (*SQLite, error) {
	write, err := open(path, "_txlock=immediate")
	if err != nil {
		return nil, err
	}
	write.SetMaxOpenConns(1)
	if err := migrate(ctx, write); err != nil {
		write.Close()
		return nil, err
	}
	read, err := open(path, "_pragma=query_only(1)")
	if err != nil {
		write.Close()
		return nil, err
	}
	read.SetMaxOpenConns(4)
	return &SQLite{write: write, read: read, now: func() time.Time { return time.Now().UTC() }}, nil
}

func open(path, extra string) (*sql.DB, error) {
	query := url.Values{"_pragma": pragmas}.Encode() + "&" + extra
	db, err := sql.Open("sqlite", "file:"+path+"?"+query)
	if err != nil {
		return nil, fmt.Errorf("open %s: %w", path, err)
	}
	return db, nil
}

// migrate runs migrations/NNNN_*.sql in order. PRAGMA user_version holds the number of the
// last one that ran.
func migrate(ctx context.Context, db *sql.DB) error {
	names, err := fs.Glob(migrations, "migrations/*.sql")
	if err != nil {
		return err
	}
	var done int
	if err := db.QueryRowContext(ctx, "PRAGMA user_version").Scan(&done); err != nil {
		return fmt.Errorf("read the schema version: %w", err)
	}
	if done > len(names) {
		return fmt.Errorf("the database is at schema version %d and this build knows %d", done, len(names))
	}
	for i, name := range names {
		version := i + 1
		if want := fmt.Sprintf("migrations/%04d_", version); !strings.HasPrefix(name, want) {
			return fmt.Errorf("%s is out of sequence, want %s*.sql", name, want)
		}
		if version <= done {
			continue
		}
		body, err := migrations.ReadFile(name)
		if err != nil {
			return err
		}
		if err := inTx(ctx, db, func(tx *sql.Tx) error {
			if _, err := tx.ExecContext(ctx, string(body)); err != nil {
				return err
			}
			_, err := tx.ExecContext(ctx, fmt.Sprintf("PRAGMA user_version = %d", version))
			return err
		}); err != nil {
			return fmt.Errorf("migration %s: %w", name, err)
		}
	}
	return nil
}

func inTx(ctx context.Context, db *sql.DB, work func(*sql.Tx) error) error {
	tx, err := db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	if err := work(tx); err != nil {
		return errors.Join(err, tx.Rollback())
	}
	return tx.Commit()
}

// ListItems returns the items, oldest first.
func (s *SQLite) ListItems(ctx context.Context) ([]Item, error) {
	rows, err := s.read.QueryContext(ctx, "SELECT id, name, created_at FROM items ORDER BY id")
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	items := []Item{}
	for rows.Next() {
		var item Item
		var created string
		if err := rows.Scan(&item.ID, &item.Name, &created); err != nil {
			return nil, err
		}
		if item.CreatedAt, err = time.Parse(time.RFC3339Nano, created); err != nil {
			return nil, fmt.Errorf("item %d: %w", item.ID, err)
		}
		items = append(items, item)
	}
	return items, rows.Err()
}

// CreateItem stores a new item and returns it.
func (s *SQLite) CreateItem(ctx context.Context, name ItemName) (Item, error) {
	item := Item{Name: name.String(), CreatedAt: s.now()}
	err := s.write.QueryRowContext(ctx,
		"INSERT INTO items (name, created_at) VALUES (?, ?) RETURNING id",
		item.Name, item.CreatedAt.Format(time.RFC3339Nano),
	).Scan(&item.ID)
	return item, err
}

// Ping reports whether both pools can reach the file.
func (s *SQLite) Ping(ctx context.Context) error {
	return errors.Join(s.write.PingContext(ctx), s.read.PingContext(ctx))
}

// Close closes both pools.
func (s *SQLite) Close() error {
	return errors.Join(s.read.Close(), s.write.Close())
}
