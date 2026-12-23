package routing

import (
	"log/slog"
	"net/http"

	"github.com/malki-nabil/blog-api/internal/service"
)

type Router struct {
    authService *service.AuthService
    postService *service.PostService
    cookieSecure bool
    logger *slog.Logger
}

func NewRouter(authService *service.AuthService, postService *service.PostService, cookieSecure bool, logger *slog.Logger) http.Handler {
    router := &Router{
        authService: authService,
        postService: postService,
        cookieSecure: cookieSecure,
        logger: logger,
    }

    mux := http.NewServeMux()

    // Health route
    mux.HandleFunc("GET /health", router.HandleHealthCheck)

    // Auth routes
    mux.HandleFunc("POST /auth/signup", router.HandleSignUp)
    mux.HandleFunc("POST /auth/signin", router.HandleSignIn)
    mux.HandleFunc("POST /auth/signout", router.HandleSignOut)
    mux.HandleFunc("DELETE /auth/account", router.requireAuth(router.HandleDeleteAccount))

    // Posts routes
    mux.HandleFunc("GET /posts", router.requireAuth(router.HandleListUserposts))
    mux.HandleFunc("POST /posts", router.requireAuth(router.HandleCreatePost))
    mux.HandleFunc("GET /posts/{id}", router.requireAuth(router.HandleGetPost))
    mux.HandleFunc("PUT /posts/{id}", router.requireAuth(router.HandleUpdatePost))
    mux.HandleFunc("DELETE /posts/{id}", router.requireAuth(router.HandleDeletePost))

    return router.logRequests(router.recoverPanics(mux))
}

func (router *Router) HandleHealthCheck(writer http.ResponseWriter, request *http.Request) {
    WriteJSON(writer, http.StatusOK, map[string]string{"Status": "OK"})
}
