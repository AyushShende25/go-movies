package httpx

import (
	"encoding/json"
	"fmt"
	"log/slog"
	"net/http"

	"github.com/AyushShende25/go-movies/internal/utils"
)

type ErrorHandler struct {
	logger *slog.Logger
}

func NewErrorHandler(logger *slog.Logger) *ErrorHandler {
	return &ErrorHandler{
		logger: logger,
	}
}

type Code string

const (
	CodeInternalError      Code = "INTERNAL_SERVER_ERROR"
	CodeNotFound           Code = "RESOURCE_NOT_FOUND"
	CodeBadRequest         Code = "BAD_REQUEST"
	CodeValidationFailed   Code = "VALIDATION_FAILED"
	CodeUnauthorized       Code = "UNAUTHORIZED"
	CodeInvalidCredentials Code = "INVALID_CREDENTIALS"
	CodeTokenExpired       Code = "TOKEN_EXPIRED"
	CodeRateLimitExceeded  Code = "RATE_LIMIT_EXCEEDED"
	CodeConflict           Code = "CONFLICT"
)

type APIError struct {
	Code    Code   `json:"code"`
	Message string `json:"message"`
	Details any    `json:"details,omitzero"`
}

func (eh *ErrorHandler) LogError(r *http.Request, err error) {
	eh.logger.Error(
		err.Error(),
		slog.String("method", r.Method),
		slog.String("uri", r.URL.RequestURI()),
		slog.String("request_id", utils.GetRequestID(r.Context())),
	)
}

func (eh *ErrorHandler) ErrorResponse(w http.ResponseWriter, r *http.Request, status int, code Code, message string, details any) {
	env := map[string]any{
		"error": APIError{
			Code:    code,
			Message: message,
			Details: details,
		},
	}

	js, err := json.Marshal(env)
	if err != nil {
		eh.LogError(r, err)
		w.WriteHeader(http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_, _ = w.Write(js)
}

func (eh *ErrorHandler) ServerErrorResponse(w http.ResponseWriter, r *http.Request, err error) {
	eh.LogError(r, err)

	message := "the server encountered a problem and could not process your request"
	eh.ErrorResponse(w, r, http.StatusInternalServerError, CodeInternalError, message, nil)
}

func (eh *ErrorHandler) NotFoundErrorResponse(w http.ResponseWriter, r *http.Request) {
	message := "the requested resource could not be found"
	eh.ErrorResponse(w, r, http.StatusNotFound, CodeNotFound, message, nil)
}

func (eh *ErrorHandler) MethodNotAllowedErrorResponse(w http.ResponseWriter, r *http.Request) {
	message := fmt.Sprintf("the %s method is not supported for this resource", r.Method)
	eh.ErrorResponse(w, r, http.StatusMethodNotAllowed, CodeBadRequest, message, nil)
}

func (eh *ErrorHandler) BadRequestErrorResponse(w http.ResponseWriter, r *http.Request, err error) {
	eh.ErrorResponse(w, r, http.StatusBadRequest, CodeBadRequest, err.Error(), nil)
}

func (eh *ErrorHandler) FailedValidationErrorResponse(w http.ResponseWriter, r *http.Request, errors map[string]string) {
	message := "one or more fields failed validation"
	eh.ErrorResponse(w, r, http.StatusUnprocessableEntity, CodeValidationFailed, message, errors)
}

func (eh *ErrorHandler) EditConflictErrorResponse(w http.ResponseWriter, r *http.Request) {
	message :=
		"unable to update the record due to an edit conflict, please try again"
	eh.ErrorResponse(w, r, http.StatusConflict, CodeConflict, message, nil)
}
