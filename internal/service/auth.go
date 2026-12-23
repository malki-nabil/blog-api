package service

import (
	"context"
	"crypto/rand"
	"encoding/base64"
	"errors"
	"fmt"
	"time"

	"golang.org/x/crypto/bcrypt"

	"github.com/malki-nabil/blog-api/internal/storage"
)

type AuthStore interface {
    CreateUser(ctx context.Context, email string, passwordHash string) (storage.User, error)
    UserByEmail(ctx context.Context, email string) (storage.User, error)
    DeleteUser(ctx context.Context, userID int64) error
    CreateSession(ctx context.Context, userID int64, tokenHash []byte, expiresAt time.Time) error
    UserBySession(ctx context.Context, tokenHash []byte) (storage.User, error)
    DeleteSession(ctx context.Context, tokenHash []byte) error
}

type Session struct {
    Token string
    ExpiresAt time.Time
}

type AuthService struct {
    store AuthStore
}

func NewAuthService(store AuthStore) *AuthService {
    return &AuthService{ store: store }
}

func (authService *AuthService) SignUp(ctx context.Context, email string, password string) (storage.User, error) {
    email = NormalizeEmail(email)
    if err := ValidateEmail(email); err != nil {
        return storage.User{}, err
    }

    if err := ValidatePassword(password); err != nil {
        return storage.User{}, err
    }

    passwordHash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost) 
    if err != nil {
        return storage.User{}, fmt.Errorf("Hash password: %w", err)
    }

    user, err := authService.store.CreateUser(ctx, email, string(passwordHash))
    if err != nil {
        if errors.Is(err, storage.ErrEmailTaken) {
            return storage.User{}, ErrEmailTaken
        }
        return storage.User{}, fmt.Errorf("Create user: %w", err)
    }

    return user, nil
}

func (authService *AuthService) SignIn(ctx context.Context, email string, password string) (storage.User, Session, error) {
    email = NormalizeEmail(email)
    if err := ValidateEmail(email); err != nil {
        return storage.User{}, Session{}, err
    }

    user, err := authService.store.UserByEmail(ctx, email)
    if err != nil {
        if errors.Is(err, storage.ErrNotFound) {
            return storage.User{}, Session{}, ErrNotFound
        }

        return storage.User{}, Session{}, fmt.Errorf("Get user by email: %w", err)
    }

    if err := bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte(password)); err != nil {
        return storage.User{}, Session{}, ErrInavlidCredentials
    }

    session, err := authService.GenerateSession(ctx, user.ID)
    if err != nil {
        return storage.User{}, Session{}, err
    }

    return user, session, nil
}

func (authService *AuthService) SignOut(ctx context.Context, token string) error {
    if token == "" {
        return nil
    }
    tokenHash := HashToken(token)
    if err := authService.store.DeleteSession(ctx, tokenHash[:]); err != nil {
        return fmt.Errorf("Delete session: %w", err)
    }

    return nil
}

func (authService *AuthService) Authenticate(ctx context.Context, token string) (storage.User, error) {
    if token == "" {
        return storage.User{}, ErrUnauthorized
    }
    tokenHash := HashToken(token)
    user, err := authService.store.UserBySession(ctx, tokenHash[:])
    if err != nil {
        if errors.Is(err, storage.ErrNotFound) {
            return storage.User{}, ErrNotFound
        }
        return storage.User{}, fmt.Errorf("Get use by session: %w", err)
    }

    return user, nil
}

func (authService *AuthService) DeleteAccount(ctx context.Context, userID int64) error {
    if err := authService.store.DeleteUser(ctx, userID); err != nil {
        if errors.Is(err, storage.ErrNotFound) {
            return ErrUnauthorized
        }
        return fmt.Errorf("Delete user: %w", err)
    }

    return nil
}

func (authService *AuthService) GenerateSession(ctx context.Context, userID int64) (Session, error) {
    tokenBytes := make([]byte, 32)
    if _, err := rand.Read(tokenBytes); err != nil {
        return Session{}, fmt.Errorf("Generate session token: %w", err)
    }

    token := base64.RawURLEncoding.EncodeToString(tokenBytes)
    tokenHash := HashToken(token)
    expiresAt := time.Now().Add(30 * 24 * time.Hour)

    if err := authService.store.CreateSession(ctx, userID, tokenHash[:], expiresAt); err != nil {
        return Session{}, fmt.Errorf("Create session token: %w", err)
    }

    return Session{ Token: token, ExpiresAt: expiresAt }, nil
}
