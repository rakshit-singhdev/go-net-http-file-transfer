package services

import (
	"context"
	"errors"
	"testing"

	"file-sharing-server/models"

	"go.mongodb.org/mongo-driver/v2/bson"
)

type testUserRepository struct {
	hasAdmin bool
	users    map[string]*models.User
	created  []models.User
}

func (r *testUserRepository) Create(_ context.Context, user models.User) error {
	r.created = append(r.created, user)
	return nil
}

func (r *testUserRepository) FindByEmail(_ context.Context, email string) (*models.User, error) {
	return r.users[email], nil
}

func (r *testUserRepository) FindByID(_ context.Context, id bson.ObjectID) (*models.User, error) {
	for _, user := range r.users {
		if user.ID == id {
			return user, nil
		}
	}
	return nil, nil
}

func (r *testUserRepository) HasAdmin(context.Context) (bool, error) {
	return r.hasAdmin, nil
}

func (r *testUserRepository) List(context.Context, int64, int64) ([]models.User, error) {
	return nil, nil
}

func (r *testUserRepository) UpdateRole(context.Context, bson.ObjectID, string) (bool, error) {
	return false, nil
}

func TestCreateAdmin(t *testing.T) {
	repository := &testUserRepository{users: make(map[string]*models.User)}
	service := NewUserService(repository)

	if err := service.CreateAdmin(context.Background(), " Admin@Example.com ", "correct-horse"); err != nil {
		t.Fatalf("CreateAdmin() error = %v", err)
	}
	if len(repository.created) != 1 {
		t.Fatalf("created users = %d, want 1", len(repository.created))
	}

	created := repository.created[0]
	if created.Role != models.RoleAdmin {
		t.Errorf("role = %q, want %q", created.Role, models.RoleAdmin)
	}
	if created.Email != "admin@example.com" {
		t.Errorf("email = %q, want normalized email", created.Email)
	}
	if created.Name != "admin" {
		t.Errorf("name = %q, want email local part", created.Name)
	}
	if !verifyPassword("correct-horse", created.PasswordHash) {
		t.Error("created password hash does not verify")
	}
}

func TestCreateAdminRejectsInvalidCredentials(t *testing.T) {
	service := NewUserService(&testUserRepository{users: make(map[string]*models.User)})
	tests := []struct {
		name     string
		email    string
		password string
		wantErr  error
	}{
		{
			name:     "invalid email",
			email:    "not-an-email",
			password: "correct-horse",
			wantErr:  ErrInvalidAdminEmail,
		},
		{
			name:     "short password",
			email:    "admin@example.com",
			password: "short",
			wantErr:  ErrAdminPasswordTooShort,
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			err := service.CreateAdmin(context.Background(), test.email, test.password)
			if !errors.Is(err, test.wantErr) {
				t.Errorf("CreateAdmin() error = %v, want %v", err, test.wantErr)
			}
		})
	}
}

func TestCreateAdminRejectsExistingAdmin(t *testing.T) {
	repository := &testUserRepository{
		hasAdmin: true,
		users:    make(map[string]*models.User),
	}
	service := NewUserService(repository)

	err := service.CreateAdmin(context.Background(), "admin@example.com", "correct-horse")
	if !errors.Is(err, ErrAdminAlreadyExists) {
		t.Fatalf("CreateAdmin() error = %v, want %v", err, ErrAdminAlreadyExists)
	}
	if len(repository.created) != 0 {
		t.Fatalf("created users = %d, want 0", len(repository.created))
	}
}
