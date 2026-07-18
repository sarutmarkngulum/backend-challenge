package apperrors

import "errors"

var (
	ErrAuthorizationHeaderRequired = errors.New("authorization header is required")
	ErrBearerTokenRequired         = errors.New("authorization header must use Bearer token")
	ErrEmailAlreadyExists          = errors.New("email already exists")
	ErrEmailRequired               = errors.New("email is required")
	ErrEncodeResponse              = errors.New("failed to encode response")
	ErrGenerateToken               = errors.New("failed to generate token")
	ErrHashPassword                = errors.New("failed to hash password")
	ErrInternalServer              = errors.New("internal server error")
	ErrInvalidEmailFormat          = errors.New("email format is invalid")
	ErrInvalidCredentials          = errors.New("invalid email or password")
	ErrInvalidIDFormat             = errors.New("invalid id format")
	ErrInvalidOrExpiredToken       = errors.New("invalid or expired token")
	ErrInvalidRequestBody          = errors.New("invalid request body")
	ErrNameRequired                = errors.New("name is required")
	ErrNoUpdateFields              = errors.New("name or email is required")
	ErrPasswordRequired            = errors.New("password is required")
	ErrUserNotFound                = errors.New("user not found")
)
