package http

import (
	"net/mail"
	"strings"

	"backend-challenge/internal/core/apperrors"
	"backend-challenge/internal/core/services"
)

func validateRegisterUserInput(input services.RegisterUserInput) error {
	if strings.TrimSpace(input.Name) == "" {
		return apperrors.ErrNameRequired
	}
	if err := validateEmail(input.Email); err != nil {
		return err
	}
	if strings.TrimSpace(input.Password) == "" {
		return apperrors.ErrPasswordRequired
	}

	return nil
}

func validateLoginUserInput(input services.LoginUserInput) error {
	if err := validateEmail(input.Email); err != nil {
		return err
	}
	if strings.TrimSpace(input.Password) == "" {
		return apperrors.ErrPasswordRequired
	}

	return nil
}

func validateUpdateUserInput(input services.UpdateUserInput) error {
	name := strings.TrimSpace(input.Name)
	email := strings.TrimSpace(input.Email)

	if name == "" && email == "" {
		return apperrors.ErrNoUpdateFields
	}

	if email != "" {
		if err := validateEmail(email); err != nil {
			return err
		}
	}

	return nil
}

func validateEmail(email string) error {
	email = strings.TrimSpace(email)
	if email == "" {
		return apperrors.ErrEmailRequired
	}

	addr, err := mail.ParseAddress(email)
	if err != nil || addr.Address != email {
		return apperrors.ErrInvalidEmailFormat
	}

	return nil
}
