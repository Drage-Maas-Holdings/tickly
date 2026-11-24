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

// CreateTicket routes the ticket by category and stores it as triaged, with a submitted
// and a triaged event, in one transaction.
func (s *SQLite) CreateTicket(ctx context.Context, requesterID int64, in TicketInput) (Ticket, error) {
	var ticket Ticket
	err := inTx(ctx, s.write, func(tx *sql.Tx) error {
		var teamID int64
		var team string
		err := tx.QueryRowContext(ctx,
			"SELECT c.team_id, t.name FROM categories c JOIN teams t ON t.id = c.team_id WHERE c.key = ?",
			in.Category).Scan(&teamID, &team)
		if errors.Is(err, sql.ErrNoRows) {
			return ErrUnknownCategory
		}
		if err != nil {
			return err
		}
		var known int
		err = tx.QueryRowContext(ctx, "SELECT 1 FROM priorities WHERE key = ?", in.Priority).Scan(&known)
		if errors.Is(err, sql.ErrNoRows) {
			return ErrUnknownPriority
		}
		if err != nil {
			return err
		}
		now := s.now()
		ticket = Ticket{
			RequesterID: requesterID,
			Subject:     in.Subject,
			Description: in.Description,
			Category:    in.Category,
			Priority:    in.Priority,
			Status:      StatusTriaged,
			Team:        team,
			CreatedAt:   now,
		}
		err = tx.QueryRowContext(ctx,
			`INSERT INTO tickets (requester_id, subject, description, category, priority, status, team_id, created_at)
			 VALUES (?, ?, ?, ?, ?, ?, ?, ?) RETURNING id`,
			ticket.RequesterID, ticket.Subject, ticket.Description, ticket.Category, ticket.Priority,
			string(ticket.Status), teamID, ticket.CreatedAt.Format(time.RFC3339Nano),
		).Scan(&ticket.ID)
		if err != nil {
			return err
		}
		at := now.Format(time.RFC3339Nano)
		for _, status := range []Status{StatusSubmitted, StatusTriaged} {
			if _, err := tx.ExecContext(ctx,
				"INSERT INTO ticket_events (ticket_id, status, at) VALUES (?, ?, ?)",
				ticket.ID, string(status), at,
			); err != nil {
				return err
			}
			ticket.Events = append(ticket.Events, Event{Status: status, At: now})
		}
		return nil
	})
	if err != nil {
		return Ticket{}, err
	}
	return ticket, nil
}

// ListTickets returns the requester's tickets, newest first.
func (s *SQLite) ListTickets(ctx context.Context, requesterID int64) ([]Ticket, error) {
	rows, err := s.read.QueryContext(ctx, ticketColumns+`
		WHERE t.requester_id = ?
		ORDER BY t.created_at DESC, t.id DESC`, requesterID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	tickets := []Ticket{}
	for rows.Next() {
		ticket, err := scanTicket(rows)
		if err != nil {
			return nil, err
		}
		tickets = append(tickets, ticket)
	}
	return tickets, rows.Err()
}

// GetTicket returns one of the requester's tickets with its events, oldest first.
func (s *SQLite) GetTicket(ctx context.Context, requesterID, id int64) (Ticket, error) {
	ticket, err := scanTicket(s.read.QueryRowContext(ctx, ticketColumns+`
		WHERE t.id = ? AND t.requester_id = ?`, id, requesterID))
	if errors.Is(err, sql.ErrNoRows) {
		return Ticket{}, ErrNotFound
	}
	if err != nil {
		return Ticket{}, err
	}
	rows, err := s.read.QueryContext(ctx,
		"SELECT status, at FROM ticket_events WHERE ticket_id = ? ORDER BY at, rowid", id)
	if err != nil {
		return Ticket{}, err
	}
	defer rows.Close()
	for rows.Next() {
		var status, at string
		if err := rows.Scan(&status, &at); err != nil {
			return Ticket{}, err
		}
		when, err := time.Parse(time.RFC3339Nano, at)
		if err != nil {
			return Ticket{}, fmt.Errorf("ticket %d event: %w", id, err)
		}
		ticket.Events = append(ticket.Events, Event{Status: Status(status), At: when})
	}
	return ticket, rows.Err()
}

// ticketColumns selects a ticket with its team's name.
const ticketColumns = `
	SELECT t.id, t.requester_id, t.subject, t.description, t.category, t.priority, t.status,
	       tm.name, COALESCE(t.assignee_id, 0), COALESCE(t.resolution_note, ''), t.created_at
	FROM tickets t JOIN teams tm ON tm.id = t.team_id`

// scanner is what both *sql.Row and *sql.Rows satisfy.
type scanner interface {
	Scan(dest ...any) error
}

// scanTicket reads the columns ticketColumns selects.
func scanTicket(row scanner) (Ticket, error) {
	var ticket Ticket
	var status, created string
	err := row.Scan(&ticket.ID, &ticket.RequesterID, &ticket.Subject, &ticket.Description,
		&ticket.Category, &ticket.Priority, &status, &ticket.Team, &ticket.Assignee,
		&ticket.ResolutionNote, &created)
	if err != nil {
		return Ticket{}, err
	}
	ticket.Status = Status(status)
	if ticket.CreatedAt, err = time.Parse(time.RFC3339Nano, created); err != nil {
		return Ticket{}, fmt.Errorf("ticket %d: %w", ticket.ID, err)
	}
	return ticket, nil
}

// Ping reports whether both pools can reach the file.
func (s *SQLite) Ping(ctx context.Context) error {
	return errors.Join(s.write.PingContext(ctx), s.read.PingContext(ctx))
}

// Close closes both pools.
func (s *SQLite) Close() error {
	return errors.Join(s.read.Close(), s.write.Close())
}
