package errors

import (
	"fmt"
	"net/http"
)

// AppError represents an application error with HTTP status code
type AppError struct {
	Code    string `json:"code"`
	Message string `json:"message"`
	Status  int    `json:"status"`
	Err     error  `json:"-"`
}

func (e *AppError) Error() string {
	if e.Err != nil {
		return fmt.Sprintf("%s: %v", e.Message, e.Err)
	}
	return e.Message
}

func (e *AppError) Unwrap() error {
	return e.Err
}

// New creates a new AppError
func New(code, message string, status int) *AppError {
	return &AppError{
		Code:    code,
		Message: message,
		Status:  status,
	}
}

// Wrap wraps an error with additional context
func Wrap(err error, code, message string, status int) *AppError {
	return &AppError{
		Code:    code,
		Message: message,
		Status:  status,
		Err:     err,
	}
}

// Common error constructors

func BadRequest(message string) *AppError {
	return New("BAD_REQUEST", message, http.StatusBadRequest)
}

func Unauthorized(message string) *AppError {
	return New("UNAUTHORIZED", message, http.StatusUnauthorized)
}

func Forbidden(message string) *AppError {
	return New("FORBIDDEN", message, http.StatusForbidden)
}

func NotFound(resource string) *AppError {
	return New("NOT_FOUND", fmt.Sprintf("%s not found", resource), http.StatusNotFound)
}

func Conflict(message string) *AppError {
	return New("CONFLICT", message, http.StatusConflict)
}

func InternalError(message string) *AppError {
	return New("INTERNAL_ERROR", message, http.StatusInternalServerError)
}

func ValidationError(message string) *AppError {
	return New("VALIDATION_ERROR", message, http.StatusUnprocessableEntity)
}

// Domain-specific errors

var (
	ErrInvalidCredentials    = Unauthorized("Invalid email or password")
	ErrTokenExpired          = Unauthorized("Token has expired")
	ErrTokenInvalid          = Unauthorized("Invalid token")
	ErrUserNotFound          = NotFound("User")
	ErrUserAlreadyExists     = Conflict("User with this email already exists")
	ErrAppointmentNotFound   = NotFound("Appointment")
	ErrAppointmentConflict   = Conflict("Time slot is already booked")
	ErrPrescriptionNotFound  = NotFound("Prescription")
	ErrPaymentFailed         = BadRequest("Payment processing failed")
	ErrInsufficientPermission = Forbidden("Insufficient permissions")
	ErrInvalidABHANumber     = BadRequest("Invalid ABHA number")
	ErrABDMConnectionFailed  = InternalError("Failed to connect to ABDM")
)

// IsNotFound checks if error is a not found error
func IsNotFound(err error) bool {
	if appErr, ok := err.(*AppError); ok {
		return appErr.Status == http.StatusNotFound
	}
	return false
}

// IsUnauthorized checks if error is an unauthorized error
func IsUnauthorized(err error) bool {
	if appErr, ok := err.(*AppError); ok {
		return appErr.Status == http.StatusUnauthorized
	}
	return false
}

// IsValidationError checks if error is a validation error
func IsValidationError(err error) bool {
	if appErr, ok := err.(*AppError); ok {
		return appErr.Code == "VALIDATION_ERROR"
	}
	return false
}
