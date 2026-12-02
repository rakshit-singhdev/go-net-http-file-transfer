package middleware

import (
	"net/http"

	"file-sharing-server/httpresponse"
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
				httpresponse.WriteError(
					w,
					http.StatusUnauthorized,
					"UNAUTHORIZED",
					"Unauthorized",
				)
				return
			}

			user, err := userRepository.FindByID(r.Context(), userID)
			if err != nil {
				httpresponse.WriteError(
					w,
					http.StatusInternalServerError,
					"PERMISSION_CHECK_FAILED",
					"Failed to verify permissions",
				)
				return
			}

			if user == nil {
				httpresponse.WriteError(
					w,
					http.StatusUnauthorized,
					"USER_NOT_FOUND",
					"User not found",
				)
				return
			}

			if user.Role != models.RoleAdmin {
				httpresponse.WriteError(
					w,
					http.StatusForbidden,
					"ADMIN_ACCESS_REQUIRED",
					"Admin access required",
				)
				return
			}

			next.ServeHTTP(w, r)
		})
	}
}
