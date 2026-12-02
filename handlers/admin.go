package handlers

import (
	"encoding/json"
	"errors"
	"log"
	"net/http"
	"strconv"

	"file-sharing-server/services"

	"go.mongodb.org/mongo-driver/v2/bson"
)

// AdminListFiles godoc
//
// @Summary List all files
// @Description Returns files belonging to all users. Admin access required.
// @Tags admin
// @Produce json
// @Security BearerAuth
// @Param page query int false "Page number" default(1)
// @Param limit query int false "Items per page" default(50)
// @Success 200 {object} ListResponse
// @Failure 401 {string} string "Unauthorized"
// @Failure 403 {string} string "Admin access required"
// @Failure 500 {string} string "Unable to retrieve files"
// @Router /api/admin/files [get]
func (h *FileHandler) AdminListFiles(w http.ResponseWriter, r *http.Request) {
	limit := int64(50)
	page := int64(1)

	if value := r.URL.Query().Get("limit"); value != "" {
		parsed, err := strconv.ParseInt(value, 10, 64)
		if err == nil && parsed > 0 {
			limit = parsed
		}
	}

	if limit > 100 {
		limit = 100
	}

	if value := r.URL.Query().Get("page"); value != "" {
		parsed, err := strconv.ParseInt(value, 10, 64)
		if err == nil && parsed > 0 && parsed <= 1_000_000 {
			page = parsed
		}
	}

	skip := (page - 1) * limit

	files, err := h.fileServices.ListAllFiles(
		r.Context(),
		limit,
		skip,
	)
	if err != nil {
		log.Println("Admin list files error:", err)
		http.Error(w, "Unable to retrieve files", http.StatusInternalServerError)
		return
	}

	response := ListResponse{
		Files: files,
		Pagination: Pagination{
			Page:  page,
			Limit: limit,
			Count: len(files),
		},
	}

	w.Header().Set("Content-Type", "application/json")

	if err := json.NewEncoder(w).Encode(response); err != nil {
		log.Println("Admin list response encoding error:", err)
	}
}

// AdminListUsers godoc
//
//	@Summary	List all users
//	@Description	Returns registered users with pagination. Admin access required.
//	@Tags		admin
//	@Produce	json
//	@Security	BearerAuth
//	@Param		page	query	int	false	"Page number"
//	@Param		limit	query	int	false	"Number of users per page"
//	@Success	200	{object}	UserListResponse
//	@Failure	401	{string}	string	"Unauthorized"
//	@Failure	403	{string}	string	"Admin access required"
//	@Failure	500	{string}	string	"Unable to retrieve users"
//	@Router		/api/admin/users [get]
func (h *FileHandler) AdminListUsers(
	w http.ResponseWriter,
	r *http.Request,
) {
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

	skip := (page - 1) * limit

	users, err := h.authService.ListUsers(r.Context(), limit, skip)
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

// AdminGetUser godoc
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
func (h *FileHandler) AdminGetUser(
	w http.ResponseWriter,
	r *http.Request,
) {
	id, err := bson.ObjectIDFromHex(r.PathValue("id"))
	if err != nil {
		http.Error(w, "Invalid user ID", http.StatusBadRequest)
		return
	}

	user, err := h.authService.GetUserByID(r.Context(), id)
	if err != nil {
		if errors.Is(err, services.ErrUserNotFound) {
			http.Error(w, "User not found", http.StatusNotFound)
			return
		}

		log.Println("Admin get user error:", err)
		http.Error(w, "Unable to retrieve user", http.StatusInternalServerError)
		return
	}

	response := toAuthUserResponse(user)

	w.Header().Set("Content-Type", "application/json")

	if err := json.NewEncoder(w).Encode(response); err != nil {
		log.Println("Admin user response error:", err)
	}
}
