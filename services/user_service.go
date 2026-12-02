package services

import (
	"context"
	"errors"
	"fmt"
	"net/mail"
	"strings"
	"time"

	"file-sharing-server/models"

	"go.mongodb.org/mongo-driver/v2/bson"
)

var (
	ErrUserNotFound          = errors.New("user not found")
	ErrInvalidRole           = errors.New("invalid user role")
	ErrCannotChangeOwnRole   = errors.New("cannot change your own role")
	ErrAdminAlreadyExists    = errors.New("an administrator already exists")
	ErrInvalidAdminEmail     = errors.New("a valid email address is required")
	ErrAdminPasswordTooShort = errors.New("password must be at least 8 characters")
)

type UserRepository interface {
	Create(ctx context.Context, user models.User) error
	FindByEmail(ctx context.Context, email string) (*models.User, error)
	FindByID(ctx context.Context, id bson.ObjectID) (*models.User, error)
	HasAdmin(ctx context.Context) (bool, error)
	List(ctx context.Context, limit int64, skip int64) ([]models.User, error)
	UpdateRole(ctx context.Context, id bson.ObjectID, role string) (bool, error)
}

type UserService struct {
	userRepository UserRepository
}

func NewUserService(userRepository UserRepository) *UserService {
	return &UserService{userRepository: userRepository}
}

func (s *UserService) HasAdmin(ctx context.Context) (bool, error) {
	hasAdmin, err := s.userRepository.HasAdmin(ctx)
	if err != nil {
		return false, fmt.Errorf("check for administrator: %w", err)
	}

	return hasAdmin, nil
}

func (s *UserService) CreateAdmin(
	ctx context.Context,
	email string,
	password string,
) error {
	email = strings.ToLower(strings.TrimSpace(email))
	address, err := mail.ParseAddress(email)
	if err != nil || address.Address != email {
		return ErrInvalidAdminEmail
	}
	if len(password) < 8 {
		return ErrAdminPasswordTooShort
	}

	hasAdmin, err := s.userRepository.HasAdmin(ctx)
	if err != nil {
		return fmt.Errorf("check for existing administrator: %w", err)
	}
	if hasAdmin {
		return ErrAdminAlreadyExists
	}

	existingUser, err := s.userRepository.FindByEmail(ctx, email)
	if err != nil {
		return fmt.Errorf("check admin email: %w", err)
	}
	if existingUser != nil {
		return ErrEmailAlreadyExists
	}

	now := time.Now().UTC()
	user := models.User{
		ID:           bson.NewObjectID(),
		Name:         strings.SplitN(email, "@", 2)[0],
		Email:        email,
		PasswordHash: hashPassword(password),
		Role:         models.RoleAdmin,
		CreatedAt:    now,
		UpdatedAt:    now,
	}
	if err := s.userRepository.Create(ctx, user); err != nil {
		return fmt.Errorf("create administrator: %w", err)
	}

	return nil
}

func (s *UserService) GetUserByID(
	ctx context.Context,
	id bson.ObjectID,
) (*models.User, error) {
	user, err := s.userRepository.FindByID(ctx, id)
	if err != nil {
		return nil, fmt.Errorf("get user by ID: %w", err)
	}
	if user == nil {
		return nil, ErrUserNotFound
	}

	return user, nil
}

func (s *UserService) ListUsers(
	ctx context.Context,
	limit int64,
	skip int64,
) ([]models.User, error) {
	users, err := s.userRepository.List(ctx, limit, skip)
	if err != nil {
		return nil, fmt.Errorf("list users: %w", err)
	}

	return users, nil
}

func (s *UserService) UpdateUserRole(
	ctx context.Context,
	targetUserID bson.ObjectID,
	requesterID bson.ObjectID,
	role string,
) error {
	if role != models.RoleUser && role != models.RoleAdmin {
		return ErrInvalidRole
	}
	if targetUserID == requesterID {
		return ErrCannotChangeOwnRole
	}

	updated, err := s.userRepository.UpdateRole(ctx, targetUserID, role)
	if err != nil {
		return fmt.Errorf("update user role: %w", err)
	}
	if !updated {
		return ErrUserNotFound
	}

	return nil
}
