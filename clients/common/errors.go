package common

import "fmt"

type DetailedError interface {
	error
	GetStatusCode() int
	GetHeaders() map[string][]string
	GetRawBody() string
	GetOperationID() string
	GetCode() any
}

type BaseError struct {
	Message     string
	StatusCode  int
	Headers     map[string][]string
	RawBody     string
	OperationID string
	Code        any
}

func (err *BaseError) Error() string {
	if err == nil {
		return ""
	}
	if err.OperationID != "" {
		return fmt.Sprintf("%s (%s)", err.Message, err.OperationID)
	}
	return err.Message
}
func (err *BaseError) GetStatusCode() int {
	if err == nil {
		return 0
	}
	return err.StatusCode
}
func (err *BaseError) GetHeaders() map[string][]string {
	if err == nil || err.Headers == nil {
		return map[string][]string{}
	}
	return err.Headers
}
func (err *BaseError) GetRawBody() string {
	if err == nil {
		return ""
	}
	return err.RawBody
}
func (err *BaseError) GetOperationID() string {
	if err == nil {
		return ""
	}
	return err.OperationID
}
func (err *BaseError) GetCode() any {
	if err == nil {
		return nil
	}
	return err.Code
}

type ClientError struct{ BaseError }
type RequiredError struct {
	BaseError
	Field string
}
type ApiBusinessError struct{ BaseError }
type SignatureError struct{ BaseError }
type NetworkError struct{ BaseError }
