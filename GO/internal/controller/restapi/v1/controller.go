package v1

import (
	"GO_with_C++/internal/usecase/task"
	"GO_with_C++/pkg/logger"

	"github.com/go-playground/validator/v10"
)

// V1 -.
type V1 struct {
	tk task.UseCase
	l  logger.Interface
	v  *validator.Validate
}
