package storage

import (
	"context"
	"fmt"
	"time"

	"github.com/jmoiron/sqlx"
	"github.com/pressly/goose/v3"

	"test-task-inv/internal/notification"

	_ "github.com/jackc/pgx/v5/stdlib"
)

const (
	queryTimeout      = 30 * time.Second
	maxBatchSize      = 16383
	connMaxLifetime   = 5 * time.Minute
	connMaxIdleTime   = 1 * time.Minute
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
	db.SetConnMaxLifetime(connMaxLifetime)
	db.SetConnMaxIdleTime(connMaxIdleTime)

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
	ctx, cancel := context.WithTimeout(ctx, queryTimeout)
	defer cancel()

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

func buildBatchInsert(notifications []notification.Notification) (string, []any, error) {
	if len(notifications) == 0 {
		return "", nil, nil
	}

	if len(notifications) > maxBatchSize {
		return "", nil, fmt.Errorf("batch size %d exceeds max %d", len(notifications), maxBatchSize)
	}

	query := `INSERT INTO notifications (event_id, user_id, event_type, channel) VALUES `
	args := make([]any, 0, len(notifications)*4)
	for i, n := range notifications {
		if i > 0 {
			query += ", "
		}
		query += fmt.Sprintf("($%d, $%d, $%d, $%d)", i*4+1, i*4+2, i*4+3, i*4+4)
		args = append(args, string(n.EventID), int64(n.UserID), string(n.EventType), string(n.Channel))
	}

	return query, args, nil
}

func (r *PostgresRepository) SaveNotifications(ctx context.Context, notifications []notification.Notification) error {
	query, args, err := buildBatchInsert(notifications)
	if err != nil {
		return err
	}
	if query == "" {
		return nil
	}

	ctx, cancel := context.WithTimeout(ctx, queryTimeout)
	defer cancel()

	if _, err := r.db.ExecContext(ctx, query, args...); err != nil {
		return fmt.Errorf("batch insert notifications: %w", err)
	}
	return nil
}
