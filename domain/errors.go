package domain

type ErrCode string

const (
	ErrNotFound   ErrCode = "NOT_FOUND"
	ErrValidation ErrCode = "INVALID"
)

type ClientErr interface {
	error
}

type ClientErrBase struct {
	Message string
	ErrCode ErrCode
}

func (e ClientErrBase) Error() string {
	return e.Message
}

type NotFoundError struct {
	ClientErrBase
}

func NewNotFoundError(message string) ClientErr {
	return NotFoundError{
		ClientErrBase: ClientErrBase{
			ErrCode: ErrNotFound,
			Message: message,
		},
	}
}

type ValidationError struct {
	ClientErrBase
}

func NewValidationError(message string) ClientErr {
	return ValidationError{
		ClientErrBase: ClientErrBase{
			ErrCode: ErrValidation,
			Message: message,
		},
	}
}
