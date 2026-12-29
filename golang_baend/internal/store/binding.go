package store

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
)

var (
	ErrDeviceAlreadyBound = errors.New("设备已被其他账号绑定，请先联系原主人解绑")
	ErrTicketInvalid      = errors.New("绑定码无效、已使用或已过期")
	ErrDeviceAccessDenied = errors.New("无权操作该设备")
)

type BindTicket struct {
	Token     string    `json:"token"`
	UserID    int64     `json:"user_id"`
	ExpiresAt time.Time `json:"expires_at"`
}

func (s *Store) CreateBindTicket(ctx context.Context, userID int64, ttl time.Duration) (*BindTicket, error) {
	raw := make([]byte, 6)
	if _, err := rand.Read(raw); err != nil {
		return nil, err
	}
	token := strings.ToUpper(hex.EncodeToString(raw))
	expiresAt := time.Now().UTC().Add(ttl)

	_, err := s.pool.Exec(ctx, `
		INSERT INTO device_bind_tickets (token, user_id, expires_at)
		VALUES ($1, $2, $3)
	`, token, userID, expiresAt)
	if err != nil {
		return nil, err
	}
	return &BindTicket{
		Token:     token,
		UserID:    userID,
		ExpiresAt: expiresAt,
	}, nil
}

func (s *Store) ConsumeBindTicketAndBind(ctx context.Context, token, deviceID string) (int64, error) {
	token = strings.ToUpper(strings.TrimSpace(token))
	deviceID = strings.TrimSpace(deviceID)
	if token == "" || deviceID == "" {
		return 0, ErrTicketInvalid
	}

	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return 0, err
	}
	defer func() { _ = tx.Rollback(ctx) }()

	var userID int64
	var usedID string
	var expiresAt time.Time
	err = tx.QueryRow(ctx, `
		SELECT user_id, used_device_id, expires_at
		FROM device_bind_tickets
		WHERE token = $1
		FOR UPDATE
	`, token).Scan(&userID, &usedID, &expiresAt)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return 0, ErrTicketInvalid
		}
		return 0, err
	}
	if usedID != "" || time.Now().UTC().After(expiresAt) {
		return 0, ErrTicketInvalid
	}

	// 确保设备主记录存在
	if _, err := tx.Exec(ctx, `
		INSERT INTO devices (device_id, name, device_type, online)
		VALUES ($1, $1, 'esp32_light', TRUE)
		ON CONFLICT (device_id) DO NOTHING
	`, deviceID); err != nil {
		return 0, err
	}

	// 检查设备是否已被其他账号作为 owner 绑定
	var existingOwner int64
	err = tx.QueryRow(ctx, `
		SELECT user_id FROM user_devices WHERE device_id = $1 AND is_owner = TRUE LIMIT 1
	`, deviceID).Scan(&existingOwner)
	if err == nil && existingOwner != userID {
		return 0, ErrDeviceAlreadyBound
	}
	if err != nil && !errors.Is(err, pgx.ErrNoRows) {
		return 0, err
	}

	if _, err := tx.Exec(ctx, `
		INSERT INTO user_devices (user_id, device_id, alias, is_owner)
		VALUES ($1, $2, '', TRUE)
		ON CONFLICT (user_id, device_id) DO UPDATE SET is_owner = TRUE
	`, userID, deviceID); err != nil {
		return 0, err
	}

	if _, err := tx.Exec(ctx, `
		UPDATE device_bind_tickets SET used_device_id = $2 WHERE token = $1
	`, token, deviceID); err != nil {
		return 0, err
	}

	if err := tx.Commit(ctx); err != nil {
		return 0, err
	}
	return userID, nil
}

func (s *Store) BindDeviceManual(ctx context.Context, userID int64, deviceID, alias string) error {
	deviceID = strings.TrimSpace(deviceID)
	alias = strings.TrimSpace(alias)
	if deviceID == "" {
		return fmt.Errorf("device_id 不能为空")
	}

	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback(ctx) }()

	if _, err := tx.Exec(ctx, `
		INSERT INTO devices (device_id, name, device_type, online)
		VALUES ($1, $1, 'esp32_light', FALSE)
		ON CONFLICT (device_id) DO NOTHING
	`, deviceID); err != nil {
		return err
	}

	var existingOwner int64
	err = tx.QueryRow(ctx, `
		SELECT user_id FROM user_devices WHERE device_id = $1 AND is_owner = TRUE LIMIT 1
	`, deviceID).Scan(&existingOwner)
	if err == nil && existingOwner != userID {
		return ErrDeviceAlreadyBound
	}
	if err != nil && !errors.Is(err, pgx.ErrNoRows) {
		return err
	}

	if _, err := tx.Exec(ctx, `
		INSERT INTO user_devices (user_id, device_id, alias, is_owner)
		VALUES ($1, $2, $3, TRUE)
		ON CONFLICT (user_id, device_id) DO UPDATE SET
			alias = CASE WHEN EXCLUDED.alias <> '' THEN EXCLUDED.alias ELSE user_devices.alias END,
			is_owner = TRUE
	`, userID, deviceID, alias); err != nil {
		return err
	}

	return tx.Commit(ctx)
}

func (s *Store) ListDevicesForUser(ctx context.Context, userID int64, isAdmin bool) ([]Device, error) {
	var rows pgx.Rows
	var err error
	if isAdmin {
		rows, err = s.pool.Query(ctx, `
			SELECT d.device_id, d.name, COALESCE(ud.alias, ''), COALESCE(ud.is_owner, FALSE),
			       d.device_type, d.online, d.last_seen_at, d.last_payload, d.created_at, d.updated_at
			FROM devices d
			LEFT JOIN user_devices ud ON ud.device_id = d.device_id AND ud.user_id = $1
			ORDER BY d.online DESC, d.device_id ASC
		`, userID)
	} else {
		rows, err = s.pool.Query(ctx, `
			SELECT d.device_id, d.name, ud.alias, ud.is_owner,
			       d.device_type, d.online, d.last_seen_at, d.last_payload, d.created_at, d.updated_at
			FROM user_devices ud
			INNER JOIN devices d ON d.device_id = ud.device_id
			WHERE ud.user_id = $1
			ORDER BY d.online DESC, d.device_id ASC
		`, userID)
	}
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	devices := make([]Device, 0)
	for rows.Next() {
		var d Device
		if err := rows.Scan(
			&d.DeviceID, &d.Name, &d.Alias, &d.IsOwner,
			&d.DeviceType, &d.Online, &d.LastSeenAt, &d.LastPayload, &d.CreatedAt, &d.UpdatedAt,
		); err != nil {
			return nil, err
		}
		devices = append(devices, d)
	}
	return devices, rows.Err()
}

func (s *Store) CanUserAccessDevice(ctx context.Context, userID int64, isAdmin bool, deviceID string) (bool, error) {
	if isAdmin {
		return true, nil
	}
	var exists bool
	err := s.pool.QueryRow(ctx, `
		SELECT EXISTS(SELECT 1 FROM user_devices WHERE user_id = $1 AND device_id = $2)
	`, userID, deviceID).Scan(&exists)
	return exists, err
}

func (s *Store) UpdateDeviceAlias(ctx context.Context, userID int64, isAdmin bool, deviceID, alias string) error {
	alias = strings.TrimSpace(alias)
	if isAdmin {
		tag, err := s.pool.Exec(ctx, `
			UPDATE user_devices SET alias = $2 WHERE user_id = $1 AND device_id = $3
		`, userID, alias, deviceID)
		if err != nil {
			return err
		}
		if tag.RowsAffected() == 0 {
			// admin 也可直接更新设备显示名
			_, err = s.pool.Exec(ctx, `UPDATE devices SET name = $2, updated_at = NOW() WHERE device_id = $1`, deviceID, alias)
			return err
		}
		return nil
	}
	tag, err := s.pool.Exec(ctx, `
		UPDATE user_devices SET alias = $3 WHERE user_id = $1 AND device_id = $2
	`, userID, deviceID, alias)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return ErrDeviceAccessDenied
	}
	return nil
}

func (s *Store) UnbindDevice(ctx context.Context, userID int64, isAdmin bool, deviceID string) error {
	if isAdmin {
		_, err := s.pool.Exec(ctx, `DELETE FROM user_devices WHERE device_id = $1`, deviceID)
		return err
	}
	tag, err := s.pool.Exec(ctx, `
		DELETE FROM user_devices WHERE user_id = $1 AND device_id = $2 AND is_owner = TRUE
	`, userID, deviceID)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return ErrDeviceAccessDenied
	}
	return nil
}
