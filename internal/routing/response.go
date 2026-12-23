package routing

import (
	"time"

	"github.com/malki-nabil/blog-api/internal/storage"
)

type UserResponse struct {
    ID int64 `json:"id"`
    Email string `json:"email"`
    CreatedAt time.Time `json:"created_at"`
}

func NewUserResponse(user storage.User) UserResponse {
    return UserResponse{
        ID: user.ID,
        Email: user.Email,
        CreatedAt: user.CreatedAt,
    }
}

type PostResponse struct {
    ID int64 `json:"id"`
    Title string `json:"title"`
    Content string `json:"content"`
    CreatedAt time.Time `json:"created_at"`
    UpdatedAt time.Time `json:"updated_at"`
}

func NewPostResponse(post storage.Post) PostResponse {
    return PostResponse{
        ID: post.ID,
        Title: post.Title,
        Content: post.Content,
        CreatedAt: post.CreatedAT,
        UpdatedAt: post.UpdatedAt,
    }
}

type PostsRespose struct {
    Posts []PostResponse `json:"posts"`
}
