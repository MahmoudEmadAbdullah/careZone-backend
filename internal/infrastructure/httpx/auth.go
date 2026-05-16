package httpx

import (
	"context"
	"fmt"
	"net/http"
	"strings"

	tokens "careZone-backend/internal/cores/authentication"
)

// AuthUser is the request-scoped identity attached by RequireAuth.
type AuthUser struct {
	ID      string
	Phone   string
	Country string
}

type ctxKey struct{}

var authUserKey = ctxKey{}

// RequireAuth verifies a Bearer token and stores the resulting AuthUser in
// the request context. Idiomatic Go middleware: a function that takes and
// returns http.Handler.
func RequireAuth(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		token := extractBearer(r.Header.Get("Authorization"))
		fmt.Println("token :", token)
		if token == "" {
			WriteError(w, r, Unauthorized("التوكين مفقود"))
			return
		}

		claims, err := tokens.Verify(token)
		if err != nil || claims == nil {
			WriteError(w, r, Unauthorized("التوكين غير صالح أو منتهي الصلاحية"))
			return
		}
		id, _ := claims["_id"].(string)
		phone, _ := claims["phone"].(string)
		country, _ := claims["country"].(string)
		if id == "" || phone == "" {
			WriteError(w, r, Unauthorized("التوكين غير صالح"))
			return
		}

		user := &AuthUser{ID: id, Phone: phone, Country: country}
		ctx := context.WithValue(r.Context(), authUserKey, user)
		next.ServeHTTP(w, r.WithContext(ctx))
	})
}

// CurrentUser pulls the authenticated user from the context. Returns nil if
// the request never went through RequireAuth.
func CurrentUser(r *http.Request) *AuthUser {
	u, _ := r.Context().Value(authUserKey).(*AuthUser)
	return u
}

func extractBearer(header string) string {
	if header == "" {
		return ""
	}
	for _, part := range strings.Split(header, ",") {
		trimmed := strings.Trim(strings.TrimSpace(part), `"'`)
		if trimmed == "" {
			continue
		}
		spaceIdx := strings.Index(trimmed, " ")
		if spaceIdx < 0 {
			continue
		}
		scheme := trimmed[:spaceIdx]
		token := strings.Trim(strings.TrimSpace(trimmed[spaceIdx+1:]), `"'`)
		if strings.EqualFold(scheme, "bearer") && token != "" {
			return token
		}
	}
	return ""
}
