package grpc

import (
	"context"
	"errors"
	"net/mail"
	"strings"

	"backend-challenge/internal/adapters/handler/grpc/pb"
	"backend-challenge/internal/core/apperrors"
	"backend-challenge/internal/core/services"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/types/known/timestamppb"
)

type UserServer struct {
	userpb.UnimplementedUserServiceServer
	service *services.UserService
}

func NewUserServer(service *services.UserService) *UserServer {
	return &UserServer{
		service: service,
	}
}

func (s *UserServer) CreateUser(ctx context.Context, req *userpb.CreateUserRequest) (*userpb.UserResponse, error) {
	input := services.RegisterUserInput{
		Name:     strings.TrimSpace(req.GetName()),
		Email:    strings.TrimSpace(req.GetEmail()),
		Password: req.GetPassword(),
	}

	if err := validateCreateUserInput(input); err != nil {
		return nil, toStatusError(err)
	}

	user, err := s.service.RegisterUser(ctx, input)
	if err != nil {
		return nil, toStatusError(err)
	}

	return toUserResponse(user), nil
}

func (s *UserServer) GetUser(ctx context.Context, req *userpb.GetUserRequest) (*userpb.UserResponse, error) {
	id := strings.TrimSpace(req.GetId())
	if id == "" {
		return nil, status.Error(codes.InvalidArgument, apperrors.ErrInvalidIDFormat.Error())
	}

	user, err := s.service.FindByID(ctx, id)
	if err != nil {
		return nil, toStatusError(err)
	}

	return toUserResponse(user), nil
}

func validateCreateUserInput(input services.RegisterUserInput) error {
	if input.Name == "" {
		return apperrors.ErrNameRequired
	}
	if input.Email == "" {
		return apperrors.ErrEmailRequired
	}
	if addr, err := mail.ParseAddress(input.Email); err != nil || addr.Address != input.Email {
		return apperrors.ErrInvalidEmailFormat
	}
	if strings.TrimSpace(input.Password) == "" {
		return apperrors.ErrPasswordRequired
	}

	return nil
}

func toUserResponse(user *services.UserOutput) *userpb.UserResponse {
	return &userpb.UserResponse{
		Id:        user.ID,
		Name:      user.Name,
		Email:     user.Email,
		CreatedAt: timestamppb.New(user.CreatedAt),
	}
}

func toStatusError(err error) error {
	switch {
	case errors.Is(err, apperrors.ErrNameRequired),
		errors.Is(err, apperrors.ErrEmailRequired),
		errors.Is(err, apperrors.ErrInvalidEmailFormat),
		errors.Is(err, apperrors.ErrPasswordRequired),
		errors.Is(err, apperrors.ErrInvalidIDFormat):
		return status.Error(codes.InvalidArgument, err.Error())
	case errors.Is(err, apperrors.ErrEmailAlreadyExists):
		return status.Error(codes.AlreadyExists, err.Error())
	case errors.Is(err, apperrors.ErrUserNotFound):
		return status.Error(codes.NotFound, err.Error())
	default:
		return status.Error(codes.Internal, apperrors.ErrInternalServer.Error())
	}
}
