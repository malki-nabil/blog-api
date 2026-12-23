package service

import (
	"context"
	"errors"
	"fmt"

	"github.com/malki-nabil/blog-api/internal/storage"
)

type PostStore interface {
    CreatePost(ctx context.Context, userID int64, title string, content string) (storage.Post, error)
    PostsByUser(ctx context.Context, userID int64) ([]storage.Post, error)
    PostByID(ctx context.Context, userID int64, postID int64) (storage.Post, error)
    UpdatePost(ctx context.Context, userID int64, postID int64, title string, content string) (storage.Post, error)
    DeletePost(ctx context.Context, userID int64, postID int64) error
}

type PostService struct {
    store PostStore
}

func NewPostService(store PostStore) *PostService {
    return &PostService{ store: store }
}

func (postService *PostService) Create(ctx context.Context, userID int64, title string, content string) (storage.Post, error) {
    title, content, err := ValidatePost(title, content)
    if err != nil {
        return storage.Post{}, err
    }

    post, err := postService.store.CreatePost(ctx, userID, title, content)
    if err != nil {
        return storage.Post{}, fmt.Errorf("Create post: %w", err)
    }

    return post, nil
}

func (postService *PostService) List(ctx context.Context, userID int64) ([]storage.Post, error) {
    posts, err := postService.store.PostsByUser(ctx, userID)
    if err != nil {
        return nil, fmt.Errorf("List posts: %w", err)
    }

    return posts, nil
}

func (PostService *PostService) GetByID(ctx context.Context, userID int64, postID int64) (storage.Post, error) {
    post, err := PostService.store.PostByID(ctx, userID, postID)
    if err != nil {
        if errors.Is(err, storage.ErrNotFound) {
            return storage.Post{}, ErrNotFound
        }
        return storage.Post{}, fmt.Errorf("Get post by id: %w", err)
    }

    return post, nil
}

func (postService *PostService) Update(ctx context.Context, userID int64, postID int64, title string, content string) (storage.Post, error) {
    title, content, err := ValidatePost(title, content)
    if err != nil {
        return storage.Post{}, err
    }

    post, err := postService.store.UpdatePost(ctx, userID, postID, title, content)
    if err != nil {
        if errors.Is(err, storage.ErrNotFound) {
            return storage.Post{}, ErrNotFound
        }
        return storage.Post{}, fmt.Errorf("Update post: %w", err)
    }

    return post, nil
}

func (postService *PostService) Delete(ctx context.Context, userID int64, postID int64) error {
    if err := postService.store.DeletePost(ctx, userID, postID); err != nil {
        if errors.Is(err, storage.ErrNotFound) {
            return ErrNotFound
        }
        return fmt.Errorf("Delete post: %w", err)
    }

    return nil
}
