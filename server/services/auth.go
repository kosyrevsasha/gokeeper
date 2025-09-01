package services

import (
	"context"
	"crypto/rand"
	"crypto/subtle"
	"encoding/base64"
	"errors"
	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
	"kosyrevsasha/gokeeper/server/config"
	"kosyrevsasha/gokeeper/server/storage"
	"strings"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"golang.org/x/crypto/argon2"
)

// Tokens - object with auth data
type Tokens struct {
	AccessToken  string `json:"access_token"`
	RefreshToken string `json:"refresh_token"`
	ExpiresIn    int64  `json:"expires_in"`
}

const (
	saltLen   = 16
	argonTime = 1
	argonMem  = 64 * 1024
	argonPar  = 4
	keyLen    = 32
)

func verifyPassword(b64Stored string, plain string) bool {
	raw, err := base64.StdEncoding.DecodeString(b64Stored)
	if err != nil || len(raw) < saltLen+keyLen {
		return false
	}
	salt := raw[:saltLen]
	dst := raw[saltLen:]
	calc := argon2.IDKey([]byte(plain), salt, argonTime, argonMem, argonPar, keyLen)
	return subtle.ConstantTimeCompare(calc, dst) == 1
}

func issueTokens(cfg config.Auth, userID uuid.UUID) (Tokens, error) {
	now := time.Now()
	// access
	access := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.MapClaims{
		"sub": userID.String(),
		"iat": now.Unix(),
		"exp": now.Add(cfg.AccessTTL).Unix(),
	})
	accessStr, err := access.SignedString(cfg.JWTSecret)
	if err != nil {
		return Tokens{}, err
	}

	// refresh
	refresh := uuid.NewString()
	return Tokens{
		AccessToken:  accessStr,
		RefreshToken: refresh,
		ExpiresIn:    int64(cfg.AccessTTL.Seconds()),
	}, nil
}

// Login Authenticate verifies user credentials and returns the user ID on success.
func Login(ctx context.Context, db *pgxpool.Pool, cfg config.Auth, email, password string) (Tokens, error) {
	u, err := storage.GetUserByEmail(ctx, db, email)
	if err != nil {
		return Tokens{}, errors.New("invalid credentials")
	}
	if !verifyPassword(string(u.Hash), password) {
		return Tokens{}, errors.New("invalid credentials")
	}

	toks, err := issueTokens(cfg, u.ID)
	if err != nil {
		return Tokens{}, err
	}

	exp := time.Now().Add(cfg.RefreshTTL).UTC().Format(time.RFC3339)
	if err := storage.InsertSession(ctx, db, u.ID, toks.RefreshToken, exp); err != nil {
		return Tokens{}, err
	}
	return toks, nil
}

// Refresh validates a refresh token and issues a new access token,
// and optionally rotates the refresh token.
func Refresh(ctx context.Context, db *pgxpool.Pool, cfg config.Auth, refresh string, userID uuid.UUID) (Tokens, error) {
	ok, err := storage.FindSession(ctx, db, refresh)
	if err != nil || !ok {
		return Tokens{}, errors.New("invalid refresh")
	}

	toks, err := issueTokens(cfg, userID)
	if err != nil {
		return Tokens{}, err
	}

	if err := storage.DeleteSession(ctx, db, refresh); err != nil {
		return Tokens{}, err
	}
	exp := time.Now().Add(cfg.RefreshTTL).UTC().Format(time.RFC3339)
	if err := storage.InsertSession(ctx, db, userID, toks.RefreshToken, exp); err != nil {
		return Tokens{}, err
	}
	return toks, nil
}

func Logout(ctx context.Context, db *pgxpool.Pool, refresh string) error {
	return storage.DeleteSession(ctx, db, refresh)
}

// RegisterUser create new user
func RegisterUser(db *pgxpool.Pool, email, password string) error {
	email = strings.TrimSpace(email)
	if email == "" || password == "" {
		return errors.New("email and password required")
	}

	salt := make([]byte, 16)
	if _, err := rand.Read(salt); err != nil {
		return err
	}

	hash := argon2.IDKey([]byte(password), salt, 1, 64*1024, 4, 32)
	fullHash := append(salt, hash...)
	encodedHash := base64.StdEncoding.EncodeToString(fullHash)

	_, err := db.Exec(
		context.Background(),
		"INSERT INTO users (email, password_hash) VALUES ($1, $2)",
		email, []byte(encodedHash),
	)
	if err != nil {
		return errors.New("user already exists or DB error")
	}

	return nil
}
