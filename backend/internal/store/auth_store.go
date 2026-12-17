package store

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"strings"
	"time"

	"github.com/troybhareswara/aeterna-fashion/backend/internal/security"
)

const sessionDuration = 7 * 24 * time.Hour

type RegisterInput struct {
	Email      string
	Password   string
	Salutation string
	FirstName  string
	LastName   string
	Phone      string
}

func (s *Store) RegisterClient(ctx context.Context, in RegisterInput) (User, error) {
	email := strings.TrimSpace(strings.ToLower(in.Email))
	if email == "" || !strings.Contains(email, "@") {
		return User{}, fmt.Errorf("%w: valid email is required", ErrInvalidInput)
	}
	if len(in.Password) < 8 {
		return User{}, fmt.Errorf("%w: password must be at least 8 characters", ErrInvalidInput)
	}
	firstName := strings.TrimSpace(in.FirstName)
	lastName := strings.TrimSpace(in.LastName)
	if firstName == "" {
		return User{}, fmt.Errorf("%w: first name is required", ErrInvalidInput)
	}

	hash, err := security.HashPassword(in.Password)
	if err != nil {
		return User{}, err
	}

	res, err := s.db.ExecContext(ctx,
		`INSERT INTO users (email, password_hash, role, salutation, first_name, last_name, phone)
		 VALUES (?, ?, 'CLIENT', ?, ?, ?, ?)`,
		email, hash, strings.TrimSpace(in.Salutation), firstName, lastName, strings.TrimSpace(in.Phone),
	)
	if err != nil {
		if isUniqueViolation(err) {
			return User{}, fmt.Errorf("%w: email already registered", ErrConflict)
		}
		return User{}, err
	}
	id, err := res.LastInsertId()
	if err != nil {
		return User{}, err
	}
	return s.GetUserByID(ctx, id)
}

func (s *Store) Authenticate(ctx context.Context, email, password string) (User, error) {
	email = strings.TrimSpace(strings.ToLower(email))
	if email == "" || password == "" {
		return User{}, ErrUnauthorized
	}

	var u User
	var hash string
	err := s.db.QueryRowContext(ctx,
		`SELECT id, email, password_hash, role, salutation, first_name, last_name, phone, created_at
		 FROM users WHERE email = ?`,
		email,
	).Scan(&u.ID, &u.Email, &hash, &u.Role, &u.Salutation, &u.FirstName, &u.LastName, &u.Phone, &u.CreatedAt)
	if err == sql.ErrNoRows {
		return User{}, ErrUnauthorized
	}
	if err != nil {
		return User{}, err
	}
	if !security.VerifyPassword(password, hash) {
		return User{}, ErrUnauthorized
	}
	return u, nil
}

func (s *Store) GetUserByID(ctx context.Context, userID int64) (User, error) {
	var u User
	err := s.db.QueryRowContext(ctx,
		`SELECT id, email, role, salutation, first_name, last_name, phone, created_at
		 FROM users WHERE id = ?`,
		userID,
	).Scan(&u.ID, &u.Email, &u.Role, &u.Salutation, &u.FirstName, &u.LastName, &u.Phone, &u.CreatedAt)
	if err == sql.ErrNoRows {
		return User{}, ErrNotFound
	}
	return u, err
}

func (s *Store) CreateSession(ctx context.Context, userID int64, ipAddr, userAgent string) (rawToken string, csrfToken string, expiresAt time.Time, err error) {
	rawToken, err = security.RandomHex(32)
	if err != nil {
		return "", "", time.Time{}, err
	}
	csrfToken, err = security.RandomHex(32)
	if err != nil {
		return "", "", time.Time{}, err
	}
	idHash := security.SHA256Hex(rawToken)
	expiresAt = time.Now().UTC().Add(sessionDuration)

	if _, err := s.db.ExecContext(ctx,
		`INSERT INTO sessions (id_hash, user_id, csrf_token, expires_at, ip_address, user_agent)
		 VALUES (?, ?, ?, ?, ?, ?)`,
		idHash, userID, csrfToken, expiresAt.Format(time.RFC3339), ipAddr, userAgent,
	); err != nil {
		return "", "", time.Time{}, err
	}
	return rawToken, csrfToken, expiresAt, nil
}

func (s *Store) GetSession(ctx context.Context, rawToken string) (Session, error) {
	if rawToken == "" {
		return Session{}, ErrNotFound
	}
	idHash := security.SHA256Hex(rawToken)
	now := time.Now().UTC().Format(time.RFC3339)

	var sess Session
	err := s.db.QueryRowContext(ctx,
		`SELECT s.id_hash, s.user_id, s.csrf_token, s.expires_at,
		        u.id, u.email, u.role, u.salutation, u.first_name, u.last_name, u.phone, u.created_at
		 FROM sessions s
		 JOIN users u ON u.id = s.user_id
		 WHERE s.id_hash = ? AND s.expires_at > ?`,
		idHash, now,
	).Scan(
		&sess.IDHash, &sess.UserID, &sess.CSRFToken, &sess.ExpiresAt,
		&sess.User.ID, &sess.User.Email, &sess.User.Role,
		&sess.User.Salutation, &sess.User.FirstName, &sess.User.LastName, &sess.User.Phone, &sess.User.CreatedAt,
	)
	if err == sql.ErrNoRows {
		return Session{}, ErrNotFound
	}
	return sess, err
}

func (s *Store) DeleteSession(ctx context.Context, rawToken string) error {
	if rawToken == "" {
		return nil
	}
	_, err := s.db.ExecContext(ctx, `DELETE FROM sessions WHERE id_hash = ?`, security.SHA256Hex(rawToken))
	return err
}

func (s *Store) UpdateProfile(ctx context.Context, userID int64, salutation, firstName, lastName, phone string) (User, error) {
	firstName = strings.TrimSpace(firstName)
	if firstName == "" {
		return User{}, fmt.Errorf("%w: first name is required", ErrInvalidInput)
	}
	if _, err := s.db.ExecContext(ctx,
		`UPDATE users SET salutation = ?, first_name = ?, last_name = ?, phone = ? WHERE id = ?`,
		strings.TrimSpace(salutation), firstName, strings.TrimSpace(lastName), strings.TrimSpace(phone), userID,
	); err != nil {
		return User{}, err
	}
	return s.GetUserByID(ctx, userID)
}

func (s *Store) UpdatePassword(ctx context.Context, userID int64, currentPassword, newPassword, keepSessionHash string) error {
	if len(newPassword) < 8 {
		return fmt.Errorf("%w: new password must be at least 8 characters", ErrInvalidInput)
	}
	var currentHash string
	if err := s.db.QueryRowContext(ctx, `SELECT password_hash FROM users WHERE id = ?`, userID).Scan(&currentHash); err != nil {
		if err == sql.ErrNoRows {
			return ErrNotFound
		}
		return err
	}
	if !security.VerifyPassword(currentPassword, currentHash) {
		return ErrUnauthorized
	}

	nextHash, err := security.HashPassword(newPassword)
	if err != nil {
		return err
	}

	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback() }()

	if _, err := tx.ExecContext(ctx, `UPDATE users SET password_hash = ? WHERE id = ?`, nextHash, userID); err != nil {
		return err
	}
	if _, err := tx.ExecContext(ctx, `DELETE FROM sessions WHERE user_id = ? AND id_hash != ?`, userID, keepSessionHash); err != nil {
		return err
	}
	return tx.Commit()
}

func (s *Store) RecordAudit(ctx context.Context, actorUserID int64, action, entityType, entityID string, metadata any) error {
	rawMeta := "{}"
	if metadata != nil {
		if b, err := json.Marshal(metadata); err == nil {
			rawMeta = string(b)
		}
	}
	_, err := s.db.ExecContext(ctx,
		`INSERT INTO audit_logs (actor_user_id, action, entity_type, entity_id, metadata_json)
		 VALUES (?, ?, ?, ?, ?)`,
		actorUserID, action, entityType, entityID, rawMeta,
	)
	return err
}

func (s *Store) AdminListAuditLogs(ctx context.Context, limit int64) ([]AuditLog, error) {
	if limit <= 0 || limit > 200 {
		limit = 50
	}
	rows, err := s.db.QueryContext(ctx,
		`SELECT a.id, a.actor_user_id, COALESCE(u.email, ''), a.action, a.entity_type, a.entity_id, a.metadata_json, a.created_at
		 FROM audit_logs a
		 LEFT JOIN users u ON u.id = a.actor_user_id
		 ORDER BY a.id DESC
		 LIMIT ?`,
		limit,
	)
	if err != nil {
		return nil, err
	}
	defer func() { _ = rows.Close() }()

	logs := make([]AuditLog, 0)
	for rows.Next() {
		var item AuditLog
		var actorID sql.NullInt64
		if err := rows.Scan(&item.ID, &actorID, &item.ActorEmail, &item.Action, &item.EntityType, &item.EntityID, &item.MetadataJSON, &item.CreatedAt); err != nil {
			return nil, err
		}
		if actorID.Valid {
			v := actorID.Int64
			item.ActorUserID = &v
		}
		logs = append(logs, item)
	}
	return logs, rows.Err()
}
