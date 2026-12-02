package handlers

import (
	"encoding/json"
	"errors"
	"file-sharing-server/models"
	"file-sharing-server/services"
	"io"
	"net/http"
	"strings"
)

type AuthHandler struct {
	authService *services.AuthService
}

func NewAuthHandler(authService *services.AuthService) *AuthHandler {
	return &AuthHandler{
		authService: authService,
	}
}

type RegisterRequest struct {
	Name     string `json:"name" example:"Jane Doe" binding:"required"`
	Email    string `json:"email" example:"jane@example.com" format:"email" binding:"required"`
	Password string `json:"password" example:"a-strong-password" binding:"required" minLength:"8"`
}

type LoginRequest struct {
	Email    string `json:"email" example:"jane@example.com" format:"email" binding:"required"`
	Password string `json:"password" example:"a-strong-password" binding:"required"`
}

type AuthUserResponse struct {
	ID        string `json:"id" example:"507f1f77bcf86cd799439011"`
	Name      string `json:"name" example:"Jane Doe"`
	Email     string `json:"email" example:"jane@example.com" format:"email"`
	Role      string `json:"role" example:"user" enums:"user,admin"`
	CreatedAt string `json:"createdAt" example:"2026-12-02T11:30:00Z" format:"date-time"`
}

type RegisterResponse struct {
	Message string           `json:"message" example:"Registration successful"`
	User    AuthUserResponse `json:"user"`
}

type LoginResponse struct {
	Message string           `json:"message" example:"Login successful"`
	Token   string           `json:"token" example:"eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9..."`
	User    AuthUserResponse `json:"user"`
}

// Register godoc
//
//	@Summary	Register a new user
//	@Description	Creates a user account and stores the password using Argon2id.
//	@Tags			auth
//	@Accept			json
//	@Produce		json
//	@Param			request	body		RegisterRequest	true	"Registration details"
//	@Success		201		{object}	RegisterResponse
//	@Failure		400		{object}	ErrorResponse	"Invalid request body, invalid email address, or invalid registration input"
//	@Failure		409		{object}	ErrorResponse	"Email already registered"
//	@Failure		500		{object}	ErrorResponse	"Registration failed"
//	@Router			/api/auth/register [post]
func (h *AuthHandler) Register(w http.ResponseWriter, r *http.Request) {
	var req RegisterRequest

	if err := DecodeJSON(w, r, &req); err != nil {
		var maxBytesErr *http.MaxBytesError

		if errors.As(err, &maxBytesErr) {
			WriteError(w, http.StatusRequestEntityTooLarge, "REQUEST_TOO_LARGE", "Request body too large")
			return
		}

		WriteError(w, http.StatusBadRequest, "INVALID_REQUEST_BODY", "Invalid request body")
		return
	}

	if !IsValidEmail(req.Email) {
		WriteError(w, http.StatusBadRequest, "INVALID_EMAIL", "Invalid email address")
		return
	}

	if req.Password == "" || len(req.Password) > 128 {
		WriteError(w, http.StatusBadRequest, "INVALID_CREDENTIALS_INPUT", "Invalid email or password")
		return
	}

	user, err := h.authService.Register(
		r.Context(),
		req.Name,
		req.Email,
		req.Password,
	)

	if err != nil {
		switch {
		case errors.Is(err, services.ErrInvalidInput):
			WriteError(w, http.StatusBadRequest, "INVALID_REGISTRATION_INPUT", err.Error())
		case errors.Is(err, services.ErrEmailAlreadyExists):
			WriteError(w, http.StatusConflict, "EMAIL_ALREADY_EXISTS", "Email already registered")
		default:
			WriteError(w, http.StatusInternalServerError, "REGISTRATION_FAILED", "Failed to Register user")
		}
		return
	}
	WriteJSON(w, http.StatusCreated, map[string]any{
		"message": "Registration successful",
		"user":    toAuthUserResponse(user),
	})
}

// Login godoc
//
//	@Summary	Authenticate a user
//	@Description	Verifies email and password and returns a JWT access token.
//	@Tags			auth
//	@Accept			json
//	@Produce		json
//	@Param			request	body		LoginRequest	true	"Login details"
//	@Success		200		{object}	LoginResponse
//	@Failure		400		{object}	ErrorResponse	"Invalid request body, email and password are required, or invalid email address"
//	@Failure		401		{object}	ErrorResponse	"Invalid email or password"
//	@Failure		500		{object}	ErrorResponse	"Login failed"
//	@Router			/api/auth/login [post]
func (h *AuthHandler) Login(w http.ResponseWriter, r *http.Request) {
	var req LoginRequest

	if err := DecodeJSON(w, r, &req); err != nil {
		var maxBytesErr *http.MaxBytesError

		if errors.As(err, &maxBytesErr) {
			WriteError(w, http.StatusRequestEntityTooLarge, "REQUEST_TOO_LARGE", "Request body too large")
			return
		}

		WriteError(w, http.StatusBadRequest, "INVALID_REQUEST_BODY", "Invalid request body")
		return
	}
	if strings.TrimSpace(req.Email) == "" || req.Password == "" {
		WriteError(w, http.StatusBadRequest, "CREDENTIALS_REQUIRED", "Email and password are required")
		return
	}

	if !IsValidEmail(req.Email) {
		WriteError(w, http.StatusBadRequest, "INVALID_EMAIL", "Invalid email address")
		return
	}

	token, user, err := h.authService.Login(
		r.Context(),
		req.Email,
		req.Password,
	)

	if err != nil {
		if errors.Is(err, services.ErrInvalidCredentials) {
			WriteError(w, http.StatusUnauthorized, "INVALID_CREDENTIALS", "Invalid email or password")
			return
		}

		WriteError(w, http.StatusInternalServerError, "LOGIN_FAILED", "Failed to login")
		return
	}

	WriteJSON(w, http.StatusOK, map[string]any{
		"message": "Login successful",
		"token":   token,
		"user":    toAuthUserResponse(user),
	})
}

func toAuthUserResponse(user *models.User) AuthUserResponse {
	return AuthUserResponse{
		ID:        user.ID.Hex(),
		Name:      user.Name,
		Email:     user.Email,
		Role:      user.Role,
		CreatedAt: user.CreatedAt.Format("2006-01-02T15:04:05Z07:00"),
	}
}

func DecodeJSON(w http.ResponseWriter, r *http.Request, dst any) error {
	r.Body = http.MaxBytesReader(w, r.Body, 1<<20)

	decoder := json.NewDecoder(r.Body)
	decoder.DisallowUnknownFields()

	if err := decoder.Decode(dst); err != nil {
		return err
	}

	// Reject multiple JSON values in the same request.
	if err := decoder.Decode(&struct{}{}); err != io.EOF {
		if err == nil {
			return errors.New("request body must contain only one JSON value")
		}
		return err
	}

	return nil
}
