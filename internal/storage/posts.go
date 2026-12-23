package storage

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"
)

func (store *Postgres) PostsByUser(ctx context.Context, userID int64) ([]Post, error) {
    rows, err := store.pool.Query(ctx, `
        SELECT id, user_id, title, content, created_at, updated_at
        FROM posts
        WHERE user_id = $1
        ORDER BY created_at DESC, id DESC`,
        userID,
    )
    if err != nil {
        return nil, fmt.Errorf("Select posts: %w", err)
    }

    defer rows.Close()

    posts := make([]Post, 0)
    for rows.Next() {
        var post Post
        if err := rows.Scan(&post.ID, &post.UserID, &post.Title, &post.Content, &post.CreatedAT, &post.UpdatedAt); err != nil {
            return nil, fmt.Errorf("Scan post: %w", err)
        }

        posts = append(posts, post)
    }

    if err := rows.Err(); err != nil {
        return nil, fmt.Errorf("Iterate posts: %w", err)
    }

    return posts, nil
}

func (store *Postgres) PostByID(ctx context.Context, userID, postID int64) (Post, error) {
    var post Post
    err := store.pool.QueryRow(ctx, `
        SELECT id, user_id, title, content, created_at, updated_at
        FROM posts
        WHERE id = $1 AND user_id = $2`,
        postID, userID,
    ).Scan(&post.ID, &post.UserID, &post.Title, &post.Content, &post.CreatedAT, &post.UpdatedAt)
    if err != nil {
        if errors.Is(err, pgx.ErrNoRows) {
            return Post{}, ErrNotFound
        }

        return Post{}, fmt.Errorf("Select post: %w", err)
    }

    return post, nil
}

func (store *Postgres) CreatePost(ctx context.Context, userID int64, title string, content string) (Post, error) {
    var post Post
    err := store.pool.QueryRow(ctx, `
        INSERT INTO posts (user_id, title, content)
        VALUES ($1, $2, $3)
        RETURNING id, user_id, title, content, created_at, updated_at`, userID, title, content,
    ).Scan(&post.ID, &post.UserID, &post.Title, &post.Content, &post.CreatedAT, &post.UpdatedAt)
    if err != nil {
        return Post{}, fmt.Errorf("Insert post: %w", err)
    }
    return post, nil
}

func (store *Postgres) UpdatePost(ctx context.Context, userID, postID int64, title, content string) (Post, error) {
    var post Post
    err := store.pool.QueryRow(ctx, `
        UPDATE posts
        SET title = $1, content = $2, updated_at = NOW()
        WHERE id = $3 AND user_id = $4
        RETURNING id, user_id, title, content, created_at, updated_at`,
        title, content, postID, userID,
    ).Scan(&post.ID, &post.UserID, &post.Title, &post.Content, &post.CreatedAT, &post.UpdatedAt)
    if err != nil {
        if errors.Is(err, pgx.ErrNoRows) {
            return Post{}, ErrNotFound
        } 
        return Post{}, fmt.Errorf("Update post: %w", err)
    }

    return post, nil
}

func (store *Postgres) DeletePost(ctx context.Context, userID, postID int64) error {
    result, err := store.pool.Exec(ctx, `
    DELETE FROM posts
    WHERE id = $1 AND user_id = $2`,
    postID, userID,
    )
    if err != nil {
        return fmt.Errorf("Delete post: %w", err)
    }
    if result.RowsAffected() == 0 {
        return ErrNotFound
    }

    return nil
}
