package storage

import (
	"context"
	"errors"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
)

// User represents an account in the system.
type User struct {
	ID    uuid.UUID // ID is the user's UUID.
	Email string    // Email is unique per user.
	Hash  []byte    // Hash stores the salted password hash.
}

// GetUserByEmail returns a user by email, if it exists.
func GetUserByEmail(ctx context.Context, db *pgxpool.Pool, email string) (*User, error) {
	row := db.QueryRow(ctx, `SELECT id, email, password_hash FROM users WHERE email=$1`, email)
	var u User
	if err := row.Scan(&u.ID, &u.Email, &u.Hash); err != nil {
		return nil, err
	}
	return &u, nil
}

// InsertSession creates a new user`s session.
func InsertSession(ctx context.Context, db *pgxpool.Pool, userID uuid.UUID, refresh string, expiresAt string) error {
	_, err := db.Exec(ctx, `
		INSERT INTO sessions (user_id, refresh_token, expires_at)
		VALUES ($1, $2, $3)`, userID, refresh, expiresAt)
	return err
}

// DeleteSession drops session by refresh token.
func DeleteSession(ctx context.Context, db *pgxpool.Pool, refresh string) error {
	cmd, err := db.Exec(ctx, `DELETE FROM sessions WHERE refresh_token=$1`, refresh)
	if err != nil {
		return err
	}
	if cmd.RowsAffected() == 0 {
		return errors.New("session not found")
	}
	return nil
}

// FindSession returns a session by refresh token.
func FindSession(ctx context.Context, db *pgxpool.Pool, refresh string) (bool, error) {
	row := db.QueryRow(ctx, `SELECT 1 FROM sessions WHERE refresh_token=$1 AND expires_at > now()`, refresh)
	var one int
	if err := row.Scan(&one); err != nil {
		return false, err
	}
	return true, nil
}
