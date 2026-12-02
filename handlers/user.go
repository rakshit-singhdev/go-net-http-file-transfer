package handlers

import (
	"encoding/json"
	"errors"
	"log"
	"net/http"
	"strconv"

	"file-sharing-server/middleware"
	"file-sharing-server/services"

	"go.mongodb.org/mongo-driver/v2/bson"
)

type UserHandler struct {
	userService *services.UserService
}

func NewUserHandler(userService *services.UserService) *UserHandler {
	return &UserHandler{userService: userService}
}

// ListUsers godoc
//
//	@Summary	List all users
//	@Description	Returns registered users with pagination. Admin access required.
//	@Tags		admin
//	@Produce	json
//	@Security	BearerAuth
//	@Param		page	query	int	false	"Page number"				default(1)	minimum(1)
//	@Param		limit	query	int	false	"Number of users per page"	default(50)	minimum(1)	maximum(100)
//	@Success	200	{object}	UserListResponse
//	@Failure	400	{object}	ErrorResponse	"Invalid pagination parameter"
//	@Failure	401	{object}	ErrorResponse	"Unauthorized"
//	@Failure	403	{object}	ErrorResponse	"Admin access required"
//	@Failure	500	{object}	ErrorResponse	"Unable to retrieve users"
//	@Router		/api/admin/users [get]
func (h *UserHandler) ListUsers(w http.ResponseWriter, r *http.Request) {
	limit := int64(50)
	page := int64(1)

	if value := r.URL.Query().Get("limit"); value != "" {
		parsed, err := strconv.ParseInt(value, 10, 64)
		if err != nil || parsed < 1 {
			WriteError(w, http.StatusBadRequest, "INVALID_LIMIT", "Invalid limit")
			return
		}
		if parsed > 100 {
			parsed = 100
		}
		limit = parsed
	}

	if value := r.URL.Query().Get("page"); value != "" {
		parsed, err := strconv.ParseInt(value, 10, 64)
		if err != nil || parsed < 1 || parsed > 1_000_000 {
			WriteError(w, http.StatusBadRequest, "INVALID_PAGE", "Invalid page")
			return
		}
		page = parsed
	}

	users, err := h.userService.ListUsers(r.Context(), limit, (page-1)*limit)
	if err != nil {
		log.Println("Admin list users error:", err)
		WriteError(w, http.StatusInternalServerError, "USER_LIST_FAILED", "Unable to retrieve users")
		return
	}

	userResponses := make([]AuthUserResponse, 0, len(users))
	for i := range users {
		userResponses = append(userResponses, toAuthUserResponse(&users[i]))
	}

	response := UserListResponse{
		Users: userResponses,
		Pagination: Pagination{
			Page:  page,
			Limit: limit,
			Count: len(users),
		},
	}

	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(response); err != nil {
		log.Println("Admin users response error:", err)
	}
}

// GetUser godoc
//
//	@Summary	Get user details
//	@Description	Returns details of a registered user. Admin access required.
//	@Tags		admin
//	@Produce	json
//	@Security	BearerAuth
//	@Param		id	path		string	true	"User ID"
//	@Success	200	{object}	AuthUserResponse
//	@Failure	400	{object}	ErrorResponse	"Invalid user ID"
//	@Failure	401	{object}	ErrorResponse	"Unauthorized"
//	@Failure	403	{object}	ErrorResponse	"Admin access required"
//	@Failure	404	{object}	ErrorResponse	"User not found"
//	@Failure	500	{object}	ErrorResponse	"Unable to retrieve user"
//	@Router		/api/admin/users/{id} [get]
func (h *UserHandler) GetUser(w http.ResponseWriter, r *http.Request) {
	id, err := bson.ObjectIDFromHex(r.PathValue("id"))
	if err != nil {
		WriteError(w, http.StatusBadRequest, "INVALID_USER_ID", "Invalid user ID")
		return
	}

	user, err := h.userService.GetUserByID(r.Context(), id)
	if err != nil {
		if errors.Is(err, services.ErrUserNotFound) {
			WriteError(w, http.StatusNotFound, "USER_NOT_FOUND", "User not found")
			return
		}

		log.Println("Admin get user error:", err)
		WriteError(w, http.StatusInternalServerError, "USER_RETRIEVAL_FAILED", "Unable to retrieve user")
		return
	}

	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(toAuthUserResponse(user)); err != nil {
		log.Println("Admin user response error:", err)
	}
}

type UpdateUserRoleRequest struct {
	Role string `json:"role" example:"user" enums:"user,admin"`
}

// UpdateRole godoc
//
//	@Summary	Update a user's role
//	@Description	Changes a user's role. Administrators cannot change their own role.
//	@Tags		admin
//	@Accept		json
//	@Produce	json
//	@Security	BearerAuth
//	@Param		id		path	string				true	"User ID"
//	@Param		request	body	UpdateUserRoleRequest	true	"New user role"
//	@Success	204		"Role updated"
//	@Failure	400		{object}	ErrorResponse	"Invalid user ID, request, role, or self-role change"
//	@Failure	401		{object}	ErrorResponse	"Unauthorized"
//	@Failure	403		{object}	ErrorResponse	"Admin access required"
//	@Failure	404		{object}	ErrorResponse	"User not found"
//	@Failure	500		{object}	ErrorResponse	"Unable to update user role"
//	@Router		/api/admin/users/{id}/role [patch]
func (h *UserHandler) UpdateRole(w http.ResponseWriter, r *http.Request) {
	targetID, err := bson.ObjectIDFromHex(r.PathValue("id"))
	if err != nil {
		WriteError(w, http.StatusBadRequest, "INVALID_USER_ID", "Invalid user ID")
		return
	}

	requesterID, ok := r.Context().Value(middleware.UserIDContextKey).(bson.ObjectID)
	if !ok {
		WriteError(w, http.StatusUnauthorized, "UNAUTHORIZED", "Unauthorized")
		return
	}

	r.Body = http.MaxBytesReader(w, r.Body, 1<<10)
	var request UpdateUserRoleRequest
	if err := json.NewDecoder(r.Body).Decode(&request); err != nil {
		WriteError(w, http.StatusBadRequest, "INVALID_REQUEST_BODY", "Invalid request body")
		return
	}

	if err := h.userService.UpdateUserRole(
		r.Context(),
		targetID,
		requesterID,
		request.Role,
	); err != nil {
		switch {
		case errors.Is(err, services.ErrInvalidRole):
			WriteError(w, http.StatusBadRequest, "INVALID_ROLE", err.Error())
		case errors.Is(err, services.ErrCannotChangeOwnRole):
			WriteError(w, http.StatusBadRequest, "SELF_ROLE_CHANGE_FORBIDDEN", err.Error())
		case errors.Is(err, services.ErrUserNotFound):
			WriteError(w, http.StatusNotFound, "USER_NOT_FOUND", "User not found")
		default:
			log.Println("Admin update user role error:", err)
			WriteError(w, http.StatusInternalServerError, "USER_ROLE_UPDATE_FAILED", "Unable to update user role")
		}
		return
	}

	w.WriteHeader(http.StatusNoContent)
}
