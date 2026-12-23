package routing

import (
	"encoding/json"
	"errors"
	"io"
	"net/http"

	"github.com/malki-nabil/blog-api/internal/service"
)

const maxRequestBodyBytes = 1 << 20

func WriteJSON(writer http.ResponseWriter, status int, payload any) {
    writer.Header().Set("Content-Type", "application/json")
    writer.WriteHeader(status)

    if payload == nil {
        return
    }

    _ = json.NewEncoder(writer).Encode(payload)
}

func WriteError(writer http.ResponseWriter, status int, message string) {
    WriteJSON(writer, status, map[string]string{"Error:": message})
}

func DecodeJSON(writer http.ResponseWriter, request *http.Request, destination any) error {
    request.Body = http.MaxBytesReader(writer, request.Body, maxRequestBodyBytes)
    decoder := json.NewDecoder(request.Body)
    decoder.DisallowUnknownFields()

    if err := decoder.Decode(destination); err != nil {
        return err
    }
    if err := decoder.Decode(&struct{}{}); !errors.Is(err, io.EOF) {
        return errors.New("Request body must contain only a single JSON object")
    }
    return nil
}

func (router *Router) HandleServiceError(writer http.ResponseWriter, request *http.Request, err error) {
    var validationError service.ValidationError

    switch {
    case errors.As(err, &validationError):
        WriteError(writer, http.StatusBadRequest, validationError.Message)
    case errors.Is(err, service.ErrEmailTaken):
        WriteError(writer, http.StatusConflict, "Email is already in use")
    case errors.Is(err, service.ErrInavlidCredentials):
        WriteError(writer, http.StatusUnauthorized, "Incorrect email or password")
    case errors.Is(err, service.ErrUnauthorized):
        WriteError(writer, http.StatusUnauthorized, "Authentication is required")
    case errors.Is(err, service.ErrNotFound):
        WriteError(writer, http.StatusNotFound, "Not found")
    default:
        router.logger.Error("Request failed",
            "error", err,
            "method", request.Method,
            "path", request.URL.Path,
        )
        WriteError(writer, http.StatusInternalServerError, "Internal server error")
    }
}
