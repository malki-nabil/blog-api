package storage

import (
	"context"
	_ "embed"
	"errors"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
)

var (
    ErrNotFound = errors.New("Not found")
    ErrEmailTaken = errors.New("Email already taken")
)

//go:embed schema.sql
var schema string


type User struct {
    ID int64
    Email string
    PasswordHash string
    CreatedAt time.Time
}

type Post struct {
    ID int64
    UserID int64
    Title string
    Content string
    CreatedAT time.Time
    UpdatedAt time.Time
}

type Postgres struct {
    pool *pgxpool.Pool
}

func NewPostgres(ctx context.Context, databaseURL string) (*Postgres, error) {
    pool, err := pgxpool.New(ctx, databaseURL)
    if err != nil {
        return nil, fmt.Errorf("Create db connection: %w", err)
    }

    if err := pool.Ping(ctx); err != nil {
        pool.Close()
        return nil, fmt.Errorf("Ping database: %w", err)
    }

    return &Postgres{ pool: pool }, nil
}

func (store *Postgres) Close() {
    store.pool.Close()
}

func (store *Postgres) Migrate(ctx context.Context) error {
    if _, err := store.pool.Exec(ctx, schema); err != nil {
        return fmt.Errorf("DB migration: %w", err)
    }

    return nil
}
