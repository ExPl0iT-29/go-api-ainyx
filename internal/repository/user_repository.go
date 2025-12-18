package repository

import (
	"context"
	"time"

	db "go-api-ainyx/db/sqlc"
)

type UserRepository interface {
	CreateUser(ctx context.Context, name string, dob string) (db.User, error)
	GetUserByID(ctx context.Context, id int32) (db.User, error)
	ListUsers(ctx context.Context) ([]db.User, error)
	UpdateUser(ctx context.Context, id int32, name string, dob string) (db.User, error)
	DeleteUser(ctx context.Context, id int32) error
}

type userRepository struct {
	queries *db.Queries
}

func NewUserRepository(q *db.Queries) UserRepository {
	return &userRepository{queries: q}
}

func parseDate(dob string) (time.Time, error) {
	return time.Parse("2006-01-02", dob)
}

func (r *userRepository) CreateUser(ctx context.Context, name string, dob string) (db.User, error) {
	parsedDob, err := parseDate(dob)
	if err != nil {
		return db.User{}, err
	}

	return r.queries.CreateUser(ctx, db.CreateUserParams{
		Name: name,
		Dob:  parsedDob,
	})
}

func (r *userRepository) GetUserByID(ctx context.Context, id int32) (db.User, error) {
	return r.queries.GetUser(ctx, id)
}

func (r *userRepository) ListUsers(ctx context.Context) ([]db.User, error) {
	return r.queries.ListUsers(ctx)
}

func (r *userRepository) UpdateUser(ctx context.Context, id int32, name string, dob string) (db.User, error) {
	parsedDob, err := parseDate(dob)
	if err != nil {
		return db.User{}, err
	}

	return r.queries.UpdateUser(ctx, db.UpdateUserParams{
		ID:   id,
		Name: name,
		Dob:  parsedDob,
	})
}

func (r *userRepository) DeleteUser(ctx context.Context, id int32) error {
	return r.queries.DeleteUser(ctx, id)
}
