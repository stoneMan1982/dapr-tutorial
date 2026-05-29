package handler

import (
	"context"
	"dapr-tutorial/api/user/v1"
	"dapr-tutorial/internal/user/model"
	"dapr-tutorial/internal/user/service"

	"google.golang.org/protobuf/types/known/timestamppb"
)

type UserGRPCHandler struct {
	userv1.UnimplementedUserServiceServer
	svc service.UserService
}

func NewUserGRPCHandler(svc service.UserService) *UserGRPCHandler {
	return &UserGRPCHandler{
		svc: svc,
	}
}

func (h *UserGRPCHandler) CreateUser(ctx context.Context, req *userv1.CreateUserRequest) (*userv1.CreateUserResponse, error) {
	user, err := h.svc.CreateUser(ctx, model.User{
		Name:  req.Name,
		Email: req.Email,
	})
	if err != nil {
		return nil, err
	}
	return &userv1.CreateUserResponse{
		User: modelToProto(user),
	}, nil
}

func (h *UserGRPCHandler) GetUser(ctx context.Context, req *userv1.GetUserRequest) (*userv1.GetUserResponse, error) {
	user, err := h.svc.GetUser(ctx, req.Id)
	if err != nil {
		return nil, err
	}
	return &userv1.GetUserResponse{
		User: modelToProto(user),
	}, nil
}

func (h *UserGRPCHandler) UpdateUser(ctx context.Context, req *userv1.UpdateUserRequest) (*userv1.UpdateUserResponse, error) {
	user, err := h.svc.UpdateUser(ctx, model.User{
		Name:  req.Name,
		Email: req.Email,
	})
	if err != nil {
		return nil, err
	}
	return &userv1.UpdateUserResponse{
		User: modelToProto(user),
	}, nil
}

func (h *UserGRPCHandler) DeleteUser(ctx context.Context, req *userv1.DeleteUserRequest) (*userv1.DeleteUserResponse, error) {
	err := h.svc.DeleteUser(ctx, req.Id)
	if err != nil {
		return nil, err
	}
	return &userv1.DeleteUserResponse{
		Success: true,
	}, nil
}

func (h *UserGRPCHandler) ListUsers(ctx context.Context, req *userv1.ListUsersRequest) (*userv1.ListUsersResponse, error) {
	query := model.UserListQuery{
		Limit: int64(req.Limit),
	}
	if req.AfterId != nil {
		query.AfterID = *req.AfterId
	}

	result, err := h.svc.ListUsers(ctx, query)
	if err != nil {
		return nil, err
	}

	protoUsers := make([]*userv1.User, len(result.Users))
	for i, u := range result.Users {
		protoUsers[i] = modelToProto(u)
	}

	return &userv1.ListUsersResponse{
		Users:      protoUsers,
		NextCursor: result.NextCursor,
	}, nil
}

func modelToProto(user *model.User) *userv1.User {
	if user == nil {
		return nil
	}
	return &userv1.User{
		Id:    user.ID.Hex(),
		Name:  user.Name,
		Email: user.Email,
		CreatedAt: &timestamppb.Timestamp{
			Seconds: user.CreatedAt,
		},
		UpdatedAt: &timestamppb.Timestamp{
			Seconds: user.UpdatedAt,
		},
	}
}

