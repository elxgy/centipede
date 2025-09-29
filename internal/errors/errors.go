package errors

import (
	"fmt"
)

type ApplicationError struct {
	Type    ErrorType
	Message string
	Cause   error
}

type ErrorType int

const (
	ErrorConfigLoad ErrorType = iota
	ErrorStorageInit
	ErrorIndexerInit
	ErrorApplicationInit
	ErrorSearchFailed
	ErrorAskFailed
	ErrorIndexingFailed
	ErrorInvalidInput
	ErrorFileAccess
	ErrorNetworkFailed
)

var errorMessages = map[ErrorType]string{
	ErrorConfigLoad:      "failed to load configuration",
	ErrorStorageInit:     "failed to initialize storage",
	ErrorIndexerInit:     "failed to initialize indexer", 
	ErrorApplicationInit: "failed to initialize application",
	ErrorSearchFailed:    "search operation failed",
	ErrorAskFailed:       "AI query failed",
	ErrorIndexingFailed:  "indexing operation failed",
	ErrorInvalidInput:    "invalid input provided",
	ErrorFileAccess:      "file access error",
	ErrorNetworkFailed:   "network operation failed",
}

func New(errorType ErrorType, cause error) *ApplicationError {
	return &ApplicationError{
		Type:    errorType,
		Message: errorMessages[errorType],
		Cause:   cause,
	}
}

func NewWithMessage(errorType ErrorType, message string, cause error) *ApplicationError {
	return &ApplicationError{
		Type:    errorType,
		Message: message,
		Cause:   cause,
	}
}

func (e *ApplicationError) Error() string {
	if e.Cause != nil {
		return fmt.Sprintf("%s: %v", e.Message, e.Cause)
	}
	return e.Message
}

func (e *ApplicationError) Unwrap() error {
	return e.Cause
}

func (e *ApplicationError) Is(target error) bool {
	if ae, ok := target.(*ApplicationError); ok {
		return e.Type == ae.Type
	}
	return false
}

func WrapConfigError(err error) error {
	return New(ErrorConfigLoad, err)
}

func WrapStorageError(err error) error {
	return New(ErrorStorageInit, err)
}

func WrapIndexerError(err error) error {
	return New(ErrorIndexerInit, err)
}

func WrapApplicationError(err error) error {
	return New(ErrorApplicationInit, err)
}