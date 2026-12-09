package app

import (
	"context"
	"crypto/pbkdf2"
	"crypto/rand"
	"crypto/sha256"
	"crypto/subtle"
	"database/sql"
	"errors"
	"strings"
)

// Caller is independent of the credential used to authenticate it.
type Caller struct{ UserID int64 }

var errInvalidCredentials = errors.New("invalid credentials")

func passwordHash(password string, salt []byte) ([]byte, error) {
	return pbkdf2.Key(sha256.New, password, salt, 600000, 32)
}

func (s *Store) createLocalAccount(ctx context.Context, username, password string) error {
	username = strings.ToLower(strings.TrimSpace(username))
	if len(username) < 3 || len(username) > 64 || len(password) < 12 || len(password) > 1024 {
		return errInvalidCredentials
	}
	for _, c := range username {
		if !(c >= 'a' && c <= 'z' || c >= '0' && c <= '9' || c == '-' || c == '_') {
			return errInvalidCredentials
		}
	}
	salt := make([]byte, 16)
	rand.Read(salt)
	hash, err := passwordHash(password, salt)
	if err != nil {
		return err
	}
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	result, err := tx.ExecContext(ctx, `INSERT INTO users DEFAULT VALUES`)
	if err != nil {
		return err
	}
	id, err := result.LastInsertId()
	if err != nil {
		return err
	}
	if _, err := tx.ExecContext(ctx, `INSERT INTO password_credentials VALUES (?, ?, ?, ?)`, id, username, salt, hash); err != nil {
		return err
	}
	return tx.Commit()
}

func (s *Store) authenticate(ctx context.Context, username, password string) (Caller, error) {
	if len(username) > 64 || len(password) > 1024 {
		return Caller{}, errInvalidCredentials
	}
	var caller Caller
	salt, expected := make([]byte, 16), make([]byte, 32)
	err := s.db.QueryRowContext(ctx, `SELECT user_id, salt, password_hash FROM password_credentials WHERE username = ?`, strings.ToLower(strings.TrimSpace(username))).Scan(&caller.UserID, &salt, &expected)
	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		return Caller{}, err
	}
	actual, err := passwordHash(password, salt)
	if err != nil {
		return Caller{}, err
	}
	if subtle.ConstantTimeCompare(actual, expected) != 1 || caller.UserID == 0 {
		return Caller{}, errInvalidCredentials
	}
	return caller, nil
}
