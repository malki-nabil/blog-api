package service

import (
	"crypto/sha256"
	"net/mail"
	"strings"
	"unicode/utf8"
)

func NormalizeEmail(email string) string {
    return strings.ToLower(strings.TrimSpace(email))
}

func ValidateEmail(email string) error {
    if email == "" {
        return ValidationError{ Message: "Email is required" }
    }

    if len(email) > 255 {
        return ValidationError{ Message: "Email must be at most 255 characters" }
    }

    valid, err := mail.ParseAddress(email)
    if err != nil || valid.Address != email || !strings.Contains(email, "@") {
        return ValidationError{ Message: "Email is Invalid" }
    }

    return nil
}

func ValidatePassword(password string) error {
    if len(password) < 8 {
        return ValidationError{ Message: "Password must be at least 8 characters" } 
    }

    if len(password) > 255 {
        return ValidationError{ Message: "Password must be at most 255 characters" }
    }

    return nil
}

func HashToken(token string) [32]byte {
    return sha256.Sum256([]byte(token))
}

func ValidatePost(title string, content string) (string, string, error) {
    title = strings.TrimSpace(title)
    content = strings.TrimSpace(content)

    if title == "" {
        return "", "", ValidationError{ Message: "Title is required" }
    }
    if utf8.RuneCountInString(title) > 100 {
        return "", "", ValidationError{ Message: "Title must be at most 100 characters" }
    }

    if content == "" {
        return "", "", ValidationError{ Message: "Blog body is required" }
    }

    return title, content, nil
}
