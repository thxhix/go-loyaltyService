package middleware

import (
	"context"
	"github.com/thxhix/go-loyaltyService/internal/config"
	"github.com/thxhix/go-loyaltyService/internal/errors"
	"net/http"
	"strings"

	"github.com/golang-jwt/jwt/v5"
)

type authCtxKey string

const UserIDKey string = "user_id"

func AuthMiddleware(cfg *config.Config) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			requestToken := r.Header.Get("Authorization")

			if requestToken == "" || !strings.HasPrefix(requestToken, "Bearer ") {
				http.Error(w, errors.ErrAuthEmptyToken.Error(), http.StatusUnauthorized)
				return
			}

			tokenStr := strings.TrimPrefix(requestToken, "Bearer ")

			token, err := jwt.Parse(tokenStr, func(token *jwt.Token) (interface{}, error) {
				if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
					return nil, jwt.ErrSignatureInvalid
				}
				return []byte(cfg.SecretKey), nil
			})

			if err != nil || !token.Valid {
				http.Error(w, errors.ErrAuthInvalidToken.Error(), http.StatusUnauthorized)
				return
			}

			if claims, ok := token.Claims.(jwt.MapClaims); ok {
				userID, ok := claims["user_id"].(string)
				if !ok {
					http.Error(w, errors.ErrAuthInvalidToken.Error(), http.StatusUnauthorized)
					return
				}

				ctx := context.WithValue(r.Context(), authCtxKey(UserIDKey), userID)
				next.ServeHTTP(w, r.WithContext(ctx))
				return
			}

			http.Error(w, errors.ErrAuthInvalidToken.Error(), http.StatusUnauthorized)
		})
	}
}

func GetUserID(ctx context.Context) (string, bool) {
	id, ok := ctx.Value(authCtxKey(UserIDKey)).(string)
	return id, ok
}
