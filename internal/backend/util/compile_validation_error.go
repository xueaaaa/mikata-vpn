package util

import (
	errors2 "errors"
	"strings"

	"github.com/go-playground/validator/v10"
	"github.com/xueaaaa/mikata-vpn/internal/errors"
)

func CompileValidationError(err error) error {
	validationErrors, ok := errors2.AsType[validator.ValidationErrors](err)
	if !ok {
		return errors.ErrInternalServerError
	}

	messages := make([]string, 0)
	for _, fieldErr := range validationErrors {
		messages = append(messages, fieldErr.Error())
	}

	return errors2.New(strings.Join(messages, "; "))
}
