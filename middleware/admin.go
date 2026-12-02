package middleware

import (
	"net/http"

	"file-sharing-server/models"
	"file-sharing-server/repositories"

	"go.mongodb.org/mongo-driver/v2/bson"
)

func AdminMiddleware(
	userRepository *repositories.UserRepository,
) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {

			userID, ok := r.Context().Value(UserIDContextKey).(bson.ObjectID)
			if !ok {
				http.Error(
					w,
					"Unauthorized",
					http.StatusUnauthorized,
				)
				return
			}

			user, err := userRepository.FindByID(r.Context(), userID)
			if err != nil {
				http.Error(
					w,
					"Failed to verify permissions",
					http.StatusInternalServerError,
				)
				return
			}

			if user == nil {
				http.Error(
					w,
					"User not found",
					http.StatusUnauthorized,
				)
				return
			}

			if user.Role != models.RoleAdmin {
				http.Error(
					w,
					"Admin access required",
					http.StatusForbidden,
				)
				return
			}

			next.ServeHTTP(w, r)
		})
	}
}
