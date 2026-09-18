package repository

import (
	"context"
	"database/sql"
	"errors"
	"time"

	"github.com/bibashjaprel/altia-auth/internal/models"
)

var ErrTokenNotFound = errors.New("refresh token not found")

type TokenRepository struct {
	db *sql.DB
}

func NewTokenRepository(db *sql.DB) *TokenRepository {
	return &TokenRepository{db: db}
}

func (r *TokenRepository) Create(ctx context.Context, userID int64, token string, expiresAt time.Time) (*models.RefreshToken, error) {
	const query = `
		INSERT INTO tokens (user_id, token, expires_at)
		VALUES ($1, $2, $3)
		RETURNING id, user_id, token, expires_at, revoked, created_at
	`
	var t models.RefreshToken
	err := r.db.QueryRowContext(ctx, query, userID, token, expiresAt).Scan(
		&t.ID, &t.UserID, &t.Token, &t.ExpiresAt, &t.Revoked, &t.CreatedAt,
	)
	if err != nil {
		return nil, err
	}
	return &t, nil
}

func (r *TokenRepository) FindByToken(ctx context.Context, token string) (*models.RefreshToken, error) {
	const query = `
		SELECT id, user_id, token, expires_at, revoked, created_at
		FROM tokens WHERE token = $1
	`
	var t models.RefreshToken
	err := r.db.QueryRowContext(ctx, query, token).Scan(
		&t.ID, &t.UserID, &t.Token, &t.ExpiresAt, &t.Revoked, &t.CreatedAt,
	)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, ErrTokenNotFound
	}
	if err != nil {
		return nil, err
	}
	return &t, nil
}

// Revoke marks a single refresh token as revoked (used on logout/refresh rotation).
func (r *TokenRepository) Revoke(ctx context.Context, token string) error {
	const query = `UPDATE tokens SET revoked = true WHERE token = $1`
	_, err := r.db.ExecContext(ctx, query, token)
	return err
}

// RevokeAllForUser revokes every outstanding refresh token for a user
// (e.g. logout-everywhere, or a security event).
func (r *TokenRepository) RevokeAllForUser(ctx context.Context, userID int64) error {
	const query = `UPDATE tokens SET revoked = true WHERE user_id = $1 AND revoked = false`
	_, err := r.db.ExecContext(ctx, query, userID)
	return err
}
