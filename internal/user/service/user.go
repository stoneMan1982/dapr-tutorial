package service

import (
	"context"
	"dapr-tutorial/internal/user/model"
	"dapr-tutorial/internal/user/repository"

	"go.mongodb.org/mongo-driver/v2/bson"
)

type UserService interface {
	CreateUser(ctx context.Context, user model.User) (*model.User, error)
	GetUser(ctx context.Context, id string) (*model.User, error)
	UpdateUser(ctx context.Context, user model.User) (*model.User, error)
	DeleteUser(ctx context.Context, id string) error
	ListUsers(ctx context.Context, query model.UserListQuery) (*model.UserListResult, error)
}

type userService struct {
	repo repository.UserRepository
}

func NewUserService(repo repository.UserRepository) UserService {
	return &userService{
		repo: repo,
	}
}

func (s *userService) CreateUser(ctx context.Context, user model.User) (*model.User, error) {
	id, err := s.repo.CreateUser(ctx, &user)
	if err != nil {
		return nil, err
	}
	user.ID, _ = bson.ObjectIDFromHex(id)
	return &user, nil
}

func (s *userService) GetUser(ctx context.Context, id string) (*model.User, error) {
	u, err := s.repo.GetUser(ctx, id)
	if err != nil {
		return nil, err
	}
	return u, nil
}

func (s *userService) UpdateUser(ctx context.Context, user model.User) (*model.User, error) {
	update := bson.M{}
	if user.Email != "" {
		update["email"] = user.Email
	}
	if user.Name != "" {
		update["name"] = user.Name
	}
	err := s.repo.UpdateUser(ctx, user.ID.Hex(), update)
	if err != nil {
		return nil, err
	}
	return &user, nil
}

func (s *userService) DeleteUser(ctx context.Context, id string) error {
	err := s.repo.DeleteUser(ctx, id)
	if err != nil {
		return err
	}
	return nil
}


func (s *userService) ListUsers(ctx context.Context, query model.UserListQuery) (*model.UserListResult, error) {
	u, err := s.repo.ListUsers(ctx, query)
	if err != nil {
		return nil, err
	}
	return u, nil
}
