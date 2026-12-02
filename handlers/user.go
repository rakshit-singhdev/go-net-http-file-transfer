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
//	@Failure	400	{string}	string	"Invalid pagination parameter"
//	@Failure	401	{string}	string	"Unauthorized"
//	@Failure	403	{string}	string	"Admin access required"
//	@Failure	500	{string}	string	"Unable to retrieve users"
//	@Router		/api/admin/users [get]
func (h *UserHandler) ListUsers(w http.ResponseWriter, r *http.Request) {
	limit := int64(50)
	page := int64(1)

	if value := r.URL.Query().Get("limit"); value != "" {
		parsed, err := strconv.ParseInt(value, 10, 64)
		if err != nil || parsed < 1 {
			http.Error(w, "Invalid limit", http.StatusBadRequest)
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
			http.Error(w, "Invalid page", http.StatusBadRequest)
			return
		}
		page = parsed
	}

	users, err := h.userService.ListUsers(r.Context(), limit, (page-1)*limit)
	if err != nil {
		log.Println("Admin list users error:", err)
		http.Error(w, "Unable to retrieve users", http.StatusInternalServerError)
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
//	@Failure	400	{string}	string	"Invalid user ID"
//	@Failure	401	{string}	string	"Unauthorized"
//	@Failure	403	{string}	string	"Admin access required"
//	@Failure	404	{string}	string	"User not found"
//	@Failure	500	{string}	string	"Unable to retrieve user"
//	@Router		/api/admin/users/{id} [get]
func (h *UserHandler) GetUser(w http.ResponseWriter, r *http.Request) {
	id, err := bson.ObjectIDFromHex(r.PathValue("id"))
	if err != nil {
		http.Error(w, "Invalid user ID", http.StatusBadRequest)
		return
	}

	user, err := h.userService.GetUserByID(r.Context(), id)
	if err != nil {
		if errors.Is(err, services.ErrUserNotFound) {
			http.Error(w, "User not found", http.StatusNotFound)
			return
		}

		log.Println("Admin get user error:", err)
		http.Error(w, "Unable to retrieve user", http.StatusInternalServerError)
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
//	@Failure	400		{string}	string	"Invalid user ID, request, role, or self-role change"
//	@Failure	401		{string}	string	"Unauthorized"
//	@Failure	403		{string}	string	"Admin access required"
//	@Failure	404		{string}	string	"User not found"
//	@Failure	500		{string}	string	"Unable to update user role"
//	@Router		/api/admin/users/{id}/role [patch]
func (h *UserHandler) UpdateRole(w http.ResponseWriter, r *http.Request) {
	targetID, err := bson.ObjectIDFromHex(r.PathValue("id"))
	if err != nil {
		http.Error(w, "Invalid user ID", http.StatusBadRequest)
		return
	}

	requesterID, ok := r.Context().Value(middleware.UserIDContextKey).(bson.ObjectID)
	if !ok {
		http.Error(w, "Unauthorized", http.StatusUnauthorized)
		return
	}

	r.Body = http.MaxBytesReader(w, r.Body, 1<<10)
	var request UpdateUserRoleRequest
	if err := json.NewDecoder(r.Body).Decode(&request); err != nil {
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		return
	}

	if err := h.userService.UpdateUserRole(
		r.Context(),
		targetID,
		requesterID,
		request.Role,
	); err != nil {
		switch {
		case errors.Is(err, services.ErrInvalidRole),
			errors.Is(err, services.ErrCannotChangeOwnRole):
			http.Error(w, err.Error(), http.StatusBadRequest)
		case errors.Is(err, services.ErrUserNotFound):
			http.Error(w, "User not found", http.StatusNotFound)
		default:
			log.Println("Admin update user role error:", err)
			http.Error(w, "Unable to update user role", http.StatusInternalServerError)
		}
		return
	}

	w.WriteHeader(http.StatusNoContent)
}
