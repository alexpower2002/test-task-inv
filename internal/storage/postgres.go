package storage

import (
	"context"
	"fmt"

	"github.com/jmoiron/sqlx"
	"github.com/pressly/goose/v3"

	"test-task-inv/internal/notification"

	_ "github.com/jackc/pgx/v5/stdlib"
)

type PostgresRepository struct {
	db *sqlx.DB
}

func NewPostgresRepository(dsn string) (*PostgresRepository, error) {
	db, err := sqlx.Connect("pgx", dsn)
	if err != nil {
		return nil, fmt.Errorf("sqlx.Connect: %w", err)
	}
	db.SetMaxOpenConns(10)
	db.SetMaxIdleConns(2)

	if err := db.Ping(); err != nil {
		db.Close()
		return nil, fmt.Errorf("postgres ping: %w", err)
	}

	if err := goose.SetDialect("postgres"); err != nil {
		db.Close()
		return nil, fmt.Errorf("goose.SetDialect: %w", err)
	}
	if err := goose.Up(db.DB, "migrations/sql"); err != nil {
		db.Close()
		return nil, fmt.Errorf("goose.Up: %w", err)
	}

	return &PostgresRepository{db: db}, nil
}

func (r *PostgresRepository) Close() error {
	return r.db.Close()
}

func (r *PostgresRepository) TryProcessEvent(ctx context.Context, eventID notification.EventID, userID notification.UserID, eventType notification.EventType) (bool, error) {
	result, err := r.db.ExecContext(ctx,
		`INSERT INTO processed_events (event_id, user_id, event_type)
		 VALUES ($1, $2, $3)
		 ON CONFLICT (event_id) DO NOTHING`,
		string(eventID), int64(userID), string(eventType))
	if err != nil {
		return false, fmt.Errorf("try process: %w", err)
	}
	rows, err := result.RowsAffected()
	if err != nil {
		return false, fmt.Errorf("rows affected: %w", err)
	}
	return rows > 0, nil
}

func (r *PostgresRepository) SaveNotifications(ctx context.Context, notifications []notification.Notification) error {
	tx, err := r.db.BeginTxx(ctx, nil)
	if err != nil {
		return fmt.Errorf("begin tx: %w", err)
	}
	defer tx.Rollback()

	for _, n := range notifications {
		_, err := tx.ExecContext(ctx,
			`INSERT INTO notifications (event_id, user_id, channel)
			 VALUES ($1, $2, $3)
			 ON CONFLICT (event_id, channel) DO NOTHING`,
			string(n.EventID), int64(n.UserID), string(n.Channel))
		if err != nil {
			return fmt.Errorf("insert notification: %w", err)
		}
	}

	return tx.Commit()
}
