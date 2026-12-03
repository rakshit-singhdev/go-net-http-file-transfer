package middleware

import (
	"context"
	"file-sharing-server/httpresponse"
	"net/http"
	"strings"

	"github.com/golang-jwt/jwt/v5"
	"go.mongodb.org/mongo-driver/v2/bson"
)

type contextKey string

const UserIDContextKey contextKey = "userId"

func AuthMiddleware(
	jwtSecret string,
) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			authHeader := r.Header.Get("Authorization")
			if authHeader == "" {
				httpresponse.WriteError(w, http.StatusUnauthorized, "AUTHORIZATION_REQUIRED", "Missing Authorization header")
				return
			}

			parts := strings.SplitN(authHeader, " ", 2)

			if len(parts) != 2 || parts[0] != "Bearer" {
				httpresponse.WriteError(w, http.StatusUnauthorized, "INVALID_AUTHORIZATION_HEADER", "Invalid Authorization header format")
				return
			}

			tokenString := strings.TrimSpace(parts[1])

			if tokenString == "" {
				httpresponse.WriteError(w, http.StatusUnauthorized, "TOKEN_REQUIRED", "Missing token")
				return
			}

			claims := &jwt.RegisteredClaims{}

			token, err := jwt.ParseWithClaims(
				tokenString,
				claims,
				func(token *jwt.Token) (interface{}, error) {
					if token.Method != jwt.SigningMethodHS256 {
						return nil, jwt.ErrSignatureInvalid
					}

					return []byte(jwtSecret), nil
				},
				jwt.WithValidMethods([]string{jwt.SigningMethodHS256.Alg()}),
				jwt.WithIssuer("file-sharing-server"),
				jwt.WithExpirationRequired(),
			)

			if err != nil || !token.Valid {
				httpresponse.WriteError(w, http.StatusUnauthorized, "INVALID_TOKEN", "Invalid token")
				return
			}

			userID, err := bson.ObjectIDFromHex(claims.Subject)
			if err != nil {
				httpresponse.WriteError(w, http.StatusUnauthorized, "INVALID_USER_ID", "Invalid user ID")
				return
			}

			ctx := context.WithValue(r.Context(), UserIDContextKey, userID)
			next.ServeHTTP(w, r.WithContext(ctx))
		})
	}
}
