package service

import (
	"context"
	"time"

	"go-api-ainyx/internal/models"
	"go-api-ainyx/internal/repository"
)

type UserService interface {
	CreateUser(ctx context.Context, name string, dob string) (models.UserResponse, error)
	GetUser(ctx context.Context, id int32) (models.UserResponse, error)
	ListUsers(ctx context.Context) ([]models.UserResponse, error)
	UpdateUser(ctx context.Context, id int32, name string, dob string) (models.UserResponse, error)
	DeleteUser(ctx context.Context, id int32) error
}

type userService struct {
	repo repository.UserRepository
}

func NewUserService(repo repository.UserRepository) UserService {
	return &userService{repo: repo}
}

// Business logic: calculate age from DOB
func calculateAge(dob time.Time) int {
	now := time.Now()
	age := now.Year() - dob.Year()
	if now.YearDay() < dob.YearDay() {
		age--
	}
	return age
}

func (s *userService) CreateUser(ctx context.Context, name string, dob string) (models.UserResponse, error) {
	user, err := s.repo.CreateUser(ctx, name, dob)
	if err != nil {
		return models.UserResponse{}, err
	}

	return models.UserResponse{
		ID:   user.ID,
		Name: user.Name,
		Dob:  user.Dob.Format("2006-01-02"),
	}, nil
}

func (s *userService) GetUser(ctx context.Context, id int32) (models.UserResponse, error) {
	user, err := s.repo.GetUserByID(ctx, id)
	if err != nil {
		return models.UserResponse{}, err
	}

	return models.UserResponse{
		ID:   user.ID,
		Name: user.Name,
		Dob:  user.Dob.Format("2006-01-02"),
		Age:  calculateAge(user.Dob),
	}, nil
}

func (s *userService) ListUsers(ctx context.Context) ([]models.UserResponse, error) {
	users, err := s.repo.ListUsers(ctx)
	if err != nil {
		return nil, err
	}

	res := make([]models.UserResponse, 0)
	for _, u := range users {
		res = append(res, models.UserResponse{
			ID:   u.ID,
			Name: u.Name,
			Dob:  u.Dob.Format("2006-01-02"),
			Age:  calculateAge(u.Dob),
		})
	}
	return res, nil
}

func (s *userService) UpdateUser(ctx context.Context, id int32, name string, dob string) (models.UserResponse, error) {
	user, err := s.repo.UpdateUser(ctx, id, name, dob)
	if err != nil {
		return models.UserResponse{}, err
	}

	return models.UserResponse{
		ID:   user.ID,
		Name: user.Name,
		Dob:  user.Dob.Format("2006-01-02"),
	}, nil
}

func (s *userService) DeleteUser(ctx context.Context, id int32) error {
	return s.repo.DeleteUser(ctx, id)
}
