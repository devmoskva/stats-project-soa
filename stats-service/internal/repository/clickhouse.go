package repository

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/ClickHouse/clickhouse-go/v2"
	"github.com/ClickHouse/clickhouse-go/v2/lib/driver"

	"github.com/example/stats-project/stats-service/internal/models"
)



type Repository interface {
	InsertEvent(ctx context.Context, e models.Event) error
	InsertEventBatch(ctx context.Context, events []models.Event) error

	
	Counters(ctx context.Context, entity models.EntityType, id string) (Counters, error)

	
	Dynamics(ctx context.Context, entity models.EntityType, id string, action models.Action) ([]DailyPoint, error)

	
	TopEntities(ctx context.Context, entity models.EntityType, action models.Action, limit int) ([]TopEntry, error)

	
	TopUsers(ctx context.Context, entity models.EntityType, action models.Action, limit int) ([]TopEntry, error)

	Close() error
}


type Counters struct {
	Views    uint64
	Likes    uint64
	Comments uint64
	Clicks   uint64
}


type DailyPoint struct {
	Date  time.Time
	Count uint64
}


type TopEntry struct {
	ID    string
	Count uint64
}


type clickhouseRepo struct {
	conn driver.Conn
}


type Config struct {
	Addrs    []string
	Database string
	Username string
	Password string
}


func New(cfg Config) (Repository, error) {
	if len(cfg.Addrs) == 0 {
		return nil, errors.New("clickhouse: at least one address required")
	}
	conn, err := clickhouse.Open(&clickhouse.Options{
		Addr: cfg.Addrs,
		Auth: clickhouse.Auth{
			Database: cfg.Database,
			Username: cfg.Username,
			Password: cfg.Password,
		},
		DialTimeout:     5 * time.Second,
		MaxOpenConns:    10,
		MaxIdleConns:    5,
		ConnMaxLifetime: time.Hour,
	})
	if err != nil {
		return nil, fmt.Errorf("clickhouse open: %w", err)
	}

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if err := conn.Ping(ctx); err != nil {
		return nil, fmt.Errorf("clickhouse ping: %w", err)
	}
	return &clickhouseRepo{conn: conn}, nil
}




func NewFromConn(conn driver.Conn) Repository {
	return &clickhouseRepo{conn: conn}
}

func (r *clickhouseRepo) Close() error {
	if r.conn == nil {
		return nil
	}
	return r.conn.Close()
}


func (r *clickhouseRepo) InsertEvent(ctx context.Context, e models.Event) error {
	return r.InsertEventBatch(ctx, []models.Event{e})
}



func (r *clickhouseRepo) InsertEventBatch(ctx context.Context, events []models.Event) error {
	if len(events) == 0 {
		return nil
	}
	batch, err := r.conn.PrepareBatch(ctx, "INSERT INTO events (entity_type, entity_id, user_id, action, event_ts)")
	if err != nil {
		return fmt.Errorf("prepare batch: %w", err)
	}
	for _, e := range events {
		if err := batch.Append(
			string(e.EntityType),
			e.EntityID,
			e.UserID,
			string(e.Action),
			e.Timestamp,
		); err != nil {
			return fmt.Errorf("batch append: %w", err)
		}
	}
	if err := batch.Send(); err != nil {
		return fmt.Errorf("batch send: %w", err)
	}
	return nil
}


func (r *clickhouseRepo) Counters(ctx context.Context, entity models.EntityType, id string) (Counters, error) {
	if id == "" {
		return Counters{}, errors.New("entity id is empty")
	}
	const q = `
		SELECT
			countIf(action = 'view')    AS views,
			countIf(action = 'like')    AS likes,
			countIf(action = 'comment') AS comments,
			countIf(action = 'click')   AS clicks
		FROM events
		WHERE entity_type = ? AND entity_id = ?
	`
	var c Counters
	row := r.conn.QueryRow(ctx, q, string(entity), id)
	if err := row.Scan(&c.Views, &c.Likes, &c.Comments, &c.Clicks); err != nil {
		return Counters{}, fmt.Errorf("scan counters: %w", err)
	}
	return c, nil
}


func (r *clickhouseRepo) Dynamics(
	ctx context.Context,
	entity models.EntityType,
	id string,
	action models.Action,
) ([]DailyPoint, error) {
	if id == "" {
		return nil, errors.New("entity id is empty")
	}
	const q = `
		SELECT
			toDate(event_ts) AS day,
			count()          AS cnt
		FROM events
		WHERE entity_type = ?
		  AND entity_id   = ?
		  AND action      = ?
		GROUP BY day
		ORDER BY day ASC
	`
	rows, err := r.conn.Query(ctx, q, string(entity), id, string(action))
	if err != nil {
		return nil, fmt.Errorf("query dynamics: %w", err)
	}
	defer rows.Close()

	var out []DailyPoint
	for rows.Next() {
		var p DailyPoint
		if err := rows.Scan(&p.Date, &p.Count); err != nil {
			return nil, fmt.Errorf("scan dynamics: %w", err)
		}
		out = append(out, p)
	}
	return out, rows.Err()
}


func (r *clickhouseRepo) TopEntities(
	ctx context.Context,
	entity models.EntityType,
	action models.Action,
	limit int,
) ([]TopEntry, error) {
	if limit <= 0 {
		limit = 10
	}
	const q = `
		SELECT entity_id, count() AS cnt
		FROM events
		WHERE entity_type = ? AND action = ?
		GROUP BY entity_id
		ORDER BY cnt DESC
		LIMIT ?
	`
	rows, err := r.conn.Query(ctx, q, string(entity), string(action), uint64(limit))
	if err != nil {
		return nil, fmt.Errorf("query top entities: %w", err)
	}
	defer rows.Close()

	var out []TopEntry
	for rows.Next() {
		var e TopEntry
		if err := rows.Scan(&e.ID, &e.Count); err != nil {
			return nil, fmt.Errorf("scan top entity: %w", err)
		}
		out = append(out, e)
	}
	return out, rows.Err()
}



func (r *clickhouseRepo) TopUsers(
	ctx context.Context,
	entity models.EntityType,
	action models.Action,
	limit int,
) ([]TopEntry, error) {
	if limit <= 0 {
		limit = 10
	}
	const q = `
		SELECT user_id, count() AS cnt
		FROM events
		WHERE entity_type = ? AND action = ?
		GROUP BY user_id
		ORDER BY cnt DESC
		LIMIT ?
	`
	rows, err := r.conn.Query(ctx, q, string(entity), string(action), uint64(limit))
	if err != nil {
		return nil, fmt.Errorf("query top users: %w", err)
	}
	defer rows.Close()

	var out []TopEntry
	for rows.Next() {
		var e TopEntry
		if err := rows.Scan(&e.ID, &e.Count); err != nil {
			return nil, fmt.Errorf("scan top user: %w", err)
		}
		out = append(out, e)
	}
	return out, rows.Err()
}
