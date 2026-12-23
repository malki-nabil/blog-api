package routing

import (
	"net/http"
	"time"

	"github.com/malki-nabil/blog-api/internal/service"
)

type AuthRequest struct {
    Email string `json:"email"`
    Password string `json:"password"`
}

const sessionCookieName = "session"

func (router *Router) HandleSignUp(writer http.ResponseWriter, request *http.Request) {
    var credentials AuthRequest
    if err := DecodeJSON(writer, request, &credentials); err != nil {
        WriteError(writer, http.StatusBadRequest, "Invalid Request body")
        return
    }

    user, err := router.authService.SignUp(request.Context(), credentials.Email, credentials.Password)
    if err != nil {
        router.HandleServiceError(writer, request, err)      
        return
    }

    WriteJSON(writer, http.StatusCreated, NewUserResponse(user)) 
}

func (router *Router) HandleSignIn(writer http.ResponseWriter, request *http.Request) {
    var credentials AuthRequest
    if err := DecodeJSON(writer, request, &credentials); err != nil {
        WriteError(writer, http.StatusBadRequest, "Invalid request body")
        return
    }

    user, session, err := router.authService.SignIn(request.Context(), credentials.Email, credentials.Password)
    if err != nil {
        router.HandleServiceError(writer, request, err)
        return
    }

    router.SetSessionCookie(writer, session)
    WriteJSON(writer, http.StatusOK, NewUserResponse(user))
}

func (router *Router) HandleSignOut(writer http.ResponseWriter, request *http.Request) {
    if cookie, err := request.Cookie(sessionCookieName); err == nil {
        if err := router.authService.SignOut(request.Context(), cookie.Value); err != nil {
            router.HandleServiceError(writer, request, err)
            return
        }
    }

    router.ClearSessionCookie(writer)
    writer.WriteHeader(http.StatusNoContent)
}

func (router *Router) HandleDeleteAccount(writer http.ResponseWriter, request *http.Request) {
    user := CurrentUser(request)
    if err := router.authService.DeleteAccount(request.Context(), user.ID); err != nil {
        router.HandleServiceError(writer, request, err)
        return
    }

    router.ClearSessionCookie(writer)
    writer.WriteHeader(http.StatusNoContent)
}

func (router *Router) SetSessionCookie(writer http.ResponseWriter, session service.Session) {
    http.SetCookie(writer, &http.Cookie{
        Name: sessionCookieName,
        Value: session.Token,
        Path: "/",
        Expires: session.ExpiresAt,
        MaxAge: int(time.Until(session.ExpiresAt).Seconds()),
        HttpOnly: true,
        Secure: router.cookieSecure,
        SameSite: http.SameSiteLaxMode,
    })
}

func (router *Router) ClearSessionCookie(writer http.ResponseWriter) {
    http.SetCookie(writer, &http.Cookie{
        Name: sessionCookieName,
        Value: "",
        Path: "/",
        Expires: time.Unix(0, 0),
        MaxAge: -1,
        HttpOnly: true,
        Secure: router.cookieSecure,
        SameSite: http.SameSiteLaxMode,
    })
}
