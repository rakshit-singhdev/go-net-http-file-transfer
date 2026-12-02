package services

import (
	"context"
	"errors"
	"fmt"

	"file-sharing-server/models"

	"go.mongodb.org/mongo-driver/v2/bson"
)

var (
	ErrUserNotFound        = errors.New("user not found")
	ErrInvalidRole         = errors.New("invalid user role")
	ErrCannotChangeOwnRole = errors.New("cannot change your own role")
)

type UserRepository interface {
	FindByID(ctx context.Context, id bson.ObjectID) (*models.User, error)
	List(ctx context.Context, limit int64, skip int64) ([]models.User, error)
	UpdateRole(ctx context.Context, id bson.ObjectID, role string) (bool, error)
}

type UserService struct {
	userRepository UserRepository
}

func NewUserService(userRepository UserRepository) *UserService {
	return &UserService{userRepository: userRepository}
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
