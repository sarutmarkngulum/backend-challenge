package http

import (
	"errors"
	"net/http"

	"backend-challenge/internal/core/apperrors"
	"backend-challenge/internal/core/services"
)

type UserHandler struct {
	userService *services.UserService
}

func NewUserHandler(userService *services.UserService) *UserHandler {
	return &UserHandler{userService: userService}
}

func (h *UserHandler) RegisterUser(w http.ResponseWriter, r *http.Request) {
	var input services.RegisterUserInput
	if err := decodeJSON(r, &input); err != nil {
		writeAppError(w, apperrors.ErrInvalidRequestBody)
		return
	}

	if err := validateRegisterUserInput(input); err != nil {
		writeAppError(w, err)
		return
	}

	output, err := h.userService.RegisterUser(r.Context(), input)
	if err != nil {
		writeAppError(w, err)
		return
	}

	writeSuccess(w, http.StatusCreated, "user registered successfully", output)
}

func (h *UserHandler) LoginUser(w http.ResponseWriter, r *http.Request) {
	var input services.LoginUserInput
	if err := decodeJSON(r, &input); err != nil {
		writeAppError(w, apperrors.ErrInvalidRequestBody)
		return
	}

	if err := validateLoginUserInput(input); err != nil {
		writeAppError(w, err)
		return
	}

	output, err := h.userService.LoginUser(r.Context(), input)
	if err != nil {
		writeAppError(w, err)
		return
	}

	writeSuccess(w, http.StatusCreated, "login successful", output)
}

func (h *UserHandler) ListUsers(w http.ResponseWriter, r *http.Request) {
	users, err := h.userService.FindAll(r.Context())
	if err != nil {
		writeAppError(w, err)
		return
	}

	writeSuccess(w, http.StatusOK, "users retrieved successfully", users)
}

func (h *UserHandler) GetUser(w http.ResponseWriter, r *http.Request) {
	id, err := pathParam(r, "id")
	if err != nil {
		writeAppError(w, err)
		return
	}

	users, err := h.userService.FindByID(r.Context(), id)
	if err != nil {
		writeAppError(w, err)
		return
	}

	writeSuccess(w, http.StatusOK, "user retrieved successfully", users)
}

func (h *UserHandler) UpdateUser(w http.ResponseWriter, r *http.Request) {
	id, err := pathParam(r, "id")
	if err != nil {
		writeAppError(w, err)
		return
	}

	var input services.UpdateUserInput
	if err := decodeJSON(r, &input); err != nil {
		writeAppError(w, apperrors.ErrInvalidRequestBody)
		return
	}

	if err := validateUpdateUserInput(input); err != nil {
		writeAppError(w, err)
		return
	}

	outputDTO, err := h.userService.UpdateByID(r.Context(), id, input)
	if err != nil {
		writeAppError(w, err)
		return
	}

	writeSuccess(w, http.StatusOK, "user updated successfully", outputDTO)
}

func (h *UserHandler) DeleteUser(w http.ResponseWriter, r *http.Request) {
	id, err := pathParam(r, "id")
	if err != nil {
		writeAppError(w, err)
		return
	}

	err = h.userService.DeleteByID(r.Context(), id)
	if err != nil {
		writeAppError(w, err)
		return
	}

	writeSuccess(w, http.StatusOK, "user deleted successfully", services.DeleteUserOutput{Message: "user deleted"})
}

func writeAppError(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, apperrors.ErrInvalidCredentials):
		writeError(w, http.StatusUnauthorized, err.Error())
	case errors.Is(err, apperrors.ErrEmailAlreadyExists):
		writeError(w, http.StatusConflict, err.Error())
	case errors.Is(err, apperrors.ErrInvalidIDFormat):
		writeError(w, http.StatusBadRequest, err.Error())
	case errors.Is(err, apperrors.ErrInvalidRequestBody):
		writeError(w, http.StatusBadRequest, err.Error())
	case errors.Is(err, apperrors.ErrNameRequired):
		writeError(w, http.StatusBadRequest, err.Error())
	case errors.Is(err, apperrors.ErrEmailRequired):
		writeError(w, http.StatusBadRequest, err.Error())
	case errors.Is(err, apperrors.ErrInvalidEmailFormat):
		writeError(w, http.StatusBadRequest, err.Error())
	case errors.Is(err, apperrors.ErrPasswordRequired):
		writeError(w, http.StatusBadRequest, err.Error())
	case errors.Is(err, apperrors.ErrNoUpdateFields):
		writeError(w, http.StatusBadRequest, err.Error())
	case errors.Is(err, apperrors.ErrUserNotFound):
		writeError(w, http.StatusNotFound, err.Error())
	case errors.Is(err, apperrors.ErrHashPassword):
		writeError(w, http.StatusInternalServerError, apperrors.ErrInternalServer.Error())
	case errors.Is(err, apperrors.ErrGenerateToken):
		writeError(w, http.StatusInternalServerError, apperrors.ErrInternalServer.Error())
	default:
		writeError(w, http.StatusInternalServerError, apperrors.ErrInternalServer.Error())
	}
}
