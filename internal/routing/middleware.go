package routing

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"runtime/debug"
	"time"

	"github.com/malki-nabil/blog-api/internal/service"
	"github.com/malki-nabil/blog-api/internal/storage"
)

type contextKey string

const userContextKey contextKey = "user"

type statusRecoder struct {
    http.ResponseWriter
    status int
}

func (recorder *statusRecoder) WriteHeader(status int) {
    recorder.status = status
    recorder.ResponseWriter.WriteHeader(status)
}

func (router *Router) logRequests(next http.Handler) http.Handler {
    return http.HandlerFunc(func(writer http.ResponseWriter, request *http.Request) {
        startTime := time.Now()
        recoder := &statusRecoder{ ResponseWriter: writer, status: http.StatusOK }

        next.ServeHTTP(recoder, request)

        router.logger.Info("request",
            slog.String("method", request.Method),
            slog.String("path", request.URL.Path),
            slog.Int("status", recoder.status),
            slog.Duration("duration", time.Since(startTime)),
        )
    })
}

func (router *Router) recoverPanics(next http.Handler) http.Handler {
    return http.HandlerFunc(func(writer http.ResponseWriter, request *http.Request) {
        defer func() {
            recovered := recover()
            if recovered == nil { return }

            router.logger.Error("Panic recovered", 
                slog.Any("panic", recovered),
                slog.String("stack", string(debug.Stack())),
            )
            WriteError(writer, http.StatusInternalServerError, "Internal server error")
        }()
        next.ServeHTTP(writer, request)
    })
}

func (router *Router) requireAuth(next http.HandlerFunc) http.HandlerFunc {
    return func(writer http.ResponseWriter, request *http.Request) {
        cookie, err := request.Cookie(sessionCookieName)
        if err != nil {
            WriteError(writer, http.StatusUnauthorized, "Authentication required")
            return
        } 

        user, err := router.authService.Authenticate(request.Context(), cookie.Value)
        if err != nil {
            if errors.Is(err, service.ErrUnauthorized) {
                router.ClearSessionCookie(writer)
                WriteError(writer, http.StatusUnauthorized, "Invalid or expired session")
                return
            }
            router.HandleServiceError(writer, request, err)
            return
        }

        ctx := context.WithValue(request.Context(), userContextKey, user)
        next(writer, request.WithContext(ctx))
    }
}

func CurrentUser(request *http.Request) storage.User {
    user, ok := request.Context().Value(userContextKey).(storage.User)
    if !ok {
        panic("Routing: currentUser called without required auth middleware")
    }

    return user
}
