package storage

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
)

func (store *Postgres) CreateUser(ctx context.Context, email, passwordHash string) (User, error) {
    var user User
    err := store.pool.QueryRow(ctx, `
        INSERT INTO users (email, password_hash)
        VALUES ($1, $2)
        RETURNING id, email, password_hash, created_at`,
        email, passwordHash,
    ).Scan(&user.ID, &user.Email, &user.PasswordHash, &user.CreatedAt)
    if err != nil {
        var postgresError *pgconn.PgError
        if errors.As(err, &postgresError) && postgresError.Code == "23505" {
            return User{}, ErrEmailTaken
        }
    }

    return user, nil
}

func (store *Postgres) UserByEmail(ctx context.Context, email string) (User, error) {
    var user User
    err := store.pool.QueryRow(ctx, `
        SELECT id, email, password_hash, created_at
        FROM users
        WHERE email = $1`, email).Scan(&user.ID, &user.Email, &user.PasswordHash, &user.CreatedAt)
    if err != nil {
        if errors.Is(err, pgx.ErrNoRows) {
            return User{}, ErrNotFound
        }
    }

    return user, nil
}

func (store *Postgres) DeleteUser(ctx context.Context, userID int64) error {
    result, err := store.pool.Exec(ctx, `DELETE FROM users WHERE id = $1`, userID)
    if err != nil {
        return fmt.Errorf("Delete user: %w", err) 
    }

    if result.RowsAffected() == 0 {
        return ErrNotFound
    }

    return nil
}

func (store *Postgres) CreateSession(ctx context.Context, userID int64, tokenHash []byte, expiresAt time.Time) error {
    _,  err := store.pool.Exec(ctx, `
        INSERT INTO sessions (token_hash, user_id, expires_at)
        VALUES ($1, $2, $3)`,
        tokenHash, userID, expiresAt,
    )
    if err != nil {
        return fmt.Errorf("Insert session: %w", err)
    }

    return nil
}

func (store *Postgres) UserBySession(ctx context.Context, tokenHash []byte) (User, error) {
    var user User
    err := store.pool.QueryRow(ctx, `
        SELECT users.id, users.email, users.password_hash, users.created_at
        FROM sessions
        JOIN users ON users.id = session.user_id
        WHERE sessions.token_hash = $1 AND sessions.expires_at > NOW()`,
        tokenHash,
    ).Scan(&user.ID, &user.Email, &user.PasswordHash, &user.CreatedAt)
    if err != nil {
        if errors.Is(err, pgx.ErrNoRows) {
            return User{}, ErrNotFound
        }
        return User{}, fmt.Errorf("Select user by session: %w", err)
    }

    return user, nil
}

func (store *Postgres) DeleteSession(ctx context.Context, tokenHash []byte) error {
    _, err := store.pool.Exec(ctx, `DELETE FROM sessions WHERE token_hash = $1`, tokenHash)
    if err != nil {
        return fmt.Errorf("Delete session: %w", err)
    }

    return nil
}
