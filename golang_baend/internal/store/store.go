package store

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
)

type Device struct {
	DeviceID    string          `json:"device_id"`
	Name        string          `json:"name"`
	Alias       string          `json:"alias,omitempty"`
	IsOwner     bool            `json:"is_owner,omitempty"`
	DeviceType  string          `json:"device_type"`
	Online      bool            `json:"online"`
	LastSeenAt  *time.Time      `json:"last_seen_at"`
	LastPayload json.RawMessage `json:"last_payload"`
	CreatedAt   time.Time       `json:"created_at"`
	UpdatedAt   time.Time       `json:"updated_at"`
}

type TelemetryPoint struct {
	Time       time.Time       `json:"time"`
	DeviceID   string          `json:"device_id"`
	AO         *int            `json:"ao"`
	LightPct   *int            `json:"light_pct"`
	IsDark     *bool           `json:"is_dark"`
	DOVal      *int            `json:"do,omitempty"`
	RawPayload json.RawMessage `json:"raw_payload"`
}

type CommandRecord struct {
	ID         int64           `json:"id"`
	DeviceID   string          `json:"device_id"`
	Topic      string          `json:"topic"`
	Payload    json.RawMessage `json:"payload"`
	Status     string          `json:"status"`
	ErrorMsg   string          `json:"error_msg"`
	AckPayload json.RawMessage `json:"ack_payload,omitempty"`
	AckedAt    *time.Time      `json:"acked_at,omitempty"`
	CreatedAt  time.Time       `json:"created_at"`
}

type Store struct {
	pool *pgxpool.Pool
}

func New(ctx context.Context, dsn string) (*Store, error) {
	pool, err := pgxpool.New(ctx, dsn)
	if err != nil {
		return nil, fmt.Errorf("create pgx pool: %w", err)
	}
	if err := pool.Ping(ctx); err != nil {
		pool.Close()
		return nil, fmt.Errorf("ping database: %w", err)
	}
	return &Store{pool: pool}, nil
}

func (s *Store) Close() {
	s.pool.Close()
}

func (s *Store) Ping(ctx context.Context) error {
	return s.pool.Ping(ctx)
}

func (s *Store) InitSchema(ctx context.Context, sqlPath string) error {
	abs, err := filepath.Abs(sqlPath)
	if err != nil {
		return err
	}
	ddl, err := os.ReadFile(abs)
	if err != nil {
		return fmt.Errorf("read schema %s: %w", abs, err)
	}
	if _, err := s.pool.Exec(ctx, string(ddl)); err != nil {
		return fmt.Errorf("exec schema: %w", err)
	}
	return nil
}

func (s *Store) SaveTelemetry(ctx context.Context, p TelemetryPoint) error {
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback(ctx) }()

	_, err = tx.Exec(ctx, `
		INSERT INTO devices (device_id, name, device_type, online, last_seen_at, last_payload, updated_at)
		VALUES ($1, $1, 'esp32_light', TRUE, $2, $3::jsonb, NOW())
		ON CONFLICT (device_id) DO UPDATE SET
			online       = TRUE,
			last_seen_at = EXCLUDED.last_seen_at,
			last_payload = EXCLUDED.last_payload,
			updated_at   = NOW()
	`, p.DeviceID, p.Time, string(p.RawPayload))
	if err != nil {
		return fmt.Errorf("upsert device: %w", err)
	}

	_, err = tx.Exec(ctx, `
		INSERT INTO device_telemetry (time, device_id, ao, light_pct, is_dark, do_val, raw_payload)
		VALUES ($1, $2, $3, $4, $5, $6, $7::jsonb)
	`, p.Time, p.DeviceID, p.AO, p.LightPct, p.IsDark, p.DOVal, string(p.RawPayload))
	if err != nil {
		return fmt.Errorf("insert telemetry: %w", err)
	}

	return tx.Commit(ctx)
}

func (s *Store) MarkOfflineDevices(ctx context.Context, cutoff time.Time) (int64, error) {
	tag, err := s.pool.Exec(ctx, `
		UPDATE devices
		SET online = FALSE, updated_at = NOW()
		WHERE online = TRUE AND (last_seen_at IS NULL OR last_seen_at < $1)
	`, cutoff)
	if err != nil {
		return 0, err
	}
	return tag.RowsAffected(), nil
}

func (s *Store) ListDevices(ctx context.Context) ([]Device, error) {
	rows, err := s.pool.Query(ctx, `
		SELECT device_id, name, device_type, online, last_seen_at, last_payload, created_at, updated_at
		FROM devices
		ORDER BY online DESC, device_id ASC
	`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	devices := make([]Device, 0)
	for rows.Next() {
		var d Device
		if err := rows.Scan(&d.DeviceID, &d.Name, &d.DeviceType, &d.Online, &d.LastSeenAt, &d.LastPayload, &d.CreatedAt, &d.UpdatedAt); err != nil {
			return nil, err
		}
		devices = append(devices, d)
	}
	return devices, rows.Err()
}

func (s *Store) GetDevice(ctx context.Context, deviceID string) (*Device, error) {
	var d Device
	err := s.pool.QueryRow(ctx, `
		SELECT device_id, name, device_type, online, last_seen_at, last_payload, created_at, updated_at
		FROM devices
		WHERE device_id = $1
	`, deviceID).Scan(&d.DeviceID, &d.Name, &d.DeviceType, &d.Online, &d.LastSeenAt, &d.LastPayload, &d.CreatedAt, &d.UpdatedAt)
	if err != nil {
		return nil, err
	}
	return &d, nil
}

func (s *Store) QueryTelemetry(ctx context.Context, deviceID string, limit int, from, to *time.Time) ([]TelemetryPoint, error) {
	if limit <= 0 || limit > 2000 {
		limit = 120
	}

	rows, err := s.pool.Query(ctx, `
		SELECT time, device_id, ao, light_pct, is_dark, do_val, raw_payload
		FROM device_telemetry
		WHERE device_id = $1
		  AND ($2::timestamptz IS NULL OR time >= $2)
		  AND ($3::timestamptz IS NULL OR time <= $3)
		ORDER BY time DESC
		LIMIT $4
	`, deviceID, from, to, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	points := make([]TelemetryPoint, 0)
	for rows.Next() {
		var p TelemetryPoint
		if err := rows.Scan(&p.Time, &p.DeviceID, &p.AO, &p.LightPct, &p.IsDark, &p.DOVal, &p.RawPayload); err != nil {
			return nil, err
		}
		points = append(points, p)
	}
	// Reverse to ascending order for chart rendering
	for i, j := 0, len(points)-1; i < j; i, j = i+1, j-1 {
		points[i], points[j] = points[j], points[i]
	}
	return points, rows.Err()
}

func (s *Store) EnsureDevice(ctx context.Context, deviceID string) error {
	_, err := s.pool.Exec(ctx, `
		INSERT INTO devices (device_id, name, device_type, online)
		VALUES ($1, $1, 'esp32_light', FALSE)
		ON CONFLICT (device_id) DO NOTHING
	`, deviceID)
	return err
}

func (s *Store) CreateCommand(ctx context.Context, deviceID, topic string, payload json.RawMessage, status, errMsg string) (*CommandRecord, error) {
	var rec CommandRecord
	err := s.pool.QueryRow(ctx, `
		INSERT INTO device_commands (device_id, topic, payload, status, error_msg)
		VALUES ($1, $2, $3::jsonb, $4, $5)
		RETURNING id, device_id, topic, payload, status, error_msg, ack_payload, acked_at, created_at
	`, deviceID, topic, string(payload), status, errMsg).Scan(
		&rec.ID, &rec.DeviceID, &rec.Topic, &rec.Payload, &rec.Status, &rec.ErrorMsg, &rec.AckPayload, &rec.AckedAt, &rec.CreatedAt,
	)
	if err != nil {
		return nil, err
	}
	return &rec, nil
}

func (s *Store) UpdateCommandStatus(ctx context.Context, id int64, status, errMsg string) (*CommandRecord, error) {
	var rec CommandRecord
	err := s.pool.QueryRow(ctx, `
		UPDATE device_commands
		SET status = $2, error_msg = $3
		WHERE id = $1
		RETURNING id, device_id, topic, payload, status, error_msg, ack_payload, acked_at, created_at
	`, id, status, errMsg).Scan(
		&rec.ID, &rec.DeviceID, &rec.Topic, &rec.Payload, &rec.Status, &rec.ErrorMsg, &rec.AckPayload, &rec.AckedAt, &rec.CreatedAt,
	)
	if err != nil {
		return nil, err
	}
	return &rec, nil
}

func (s *Store) UpdateCommandAck(ctx context.Context, id int64, ok bool, errMsg string, ackPayload json.RawMessage) (*CommandRecord, error) {
	status := "acked"
	if !ok {
		status = "failed"
	}
	var rec CommandRecord
	err := s.pool.QueryRow(ctx, `
		UPDATE device_commands
		SET status = $2, error_msg = $3, ack_payload = $4::jsonb, acked_at = NOW()
		WHERE id = $1
		RETURNING id, device_id, topic, payload, status, error_msg, ack_payload, acked_at, created_at
	`, id, status, errMsg, string(ackPayload)).Scan(
		&rec.ID, &rec.DeviceID, &rec.Topic, &rec.Payload, &rec.Status, &rec.ErrorMsg, &rec.AckPayload, &rec.AckedAt, &rec.CreatedAt,
	)
	if err != nil {
		return nil, err
	}
	return &rec, nil
}

func (s *Store) MarkTimedOutCommands(ctx context.Context, cutoff time.Time) ([]CommandRecord, error) {
	rows, err := s.pool.Query(ctx, `
		UPDATE device_commands
		SET status = 'timeout', error_msg = 'ack timeout'
		WHERE status = 'sent' AND created_at < $1
		RETURNING id, device_id, topic, payload, status, error_msg, ack_payload, acked_at, created_at
	`, cutoff)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	list := make([]CommandRecord, 0)
	for rows.Next() {
		var r CommandRecord
		if err := rows.Scan(&r.ID, &r.DeviceID, &r.Topic, &r.Payload, &r.Status, &r.ErrorMsg, &r.AckPayload, &r.AckedAt, &r.CreatedAt); err != nil {
			return nil, err
		}
		list = append(list, r)
	}
	return list, rows.Err()
}

func (s *Store) ListCommands(ctx context.Context, deviceID string, limit int) ([]CommandRecord, error) {
	if limit <= 0 || limit > 200 {
		limit = 50
	}
	rows, err := s.pool.Query(ctx, `
		SELECT id, device_id, topic, payload, status, error_msg, ack_payload, acked_at, created_at
		FROM device_commands
		WHERE device_id = $1
		ORDER BY created_at DESC
		LIMIT $2
	`, deviceID, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	list := make([]CommandRecord, 0)
	for rows.Next() {
		var r CommandRecord
		if err := rows.Scan(&r.ID, &r.DeviceID, &r.Topic, &r.Payload, &r.Status, &r.ErrorMsg, &r.AckPayload, &r.AckedAt, &r.CreatedAt); err != nil {
			return nil, err
		}
		list = append(list, r)
	}
	return list, rows.Err()
}
