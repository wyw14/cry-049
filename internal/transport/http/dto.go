package http

import (
	"net/http"

	"github.com/cry049/pattern-platform/internal/domain"
	"github.com/gin-gonic/gin"
)

type ErrorResp struct {
	Code      string            `json:"code"`
	Message   string            `json:"message"`
	FieldErrs map[string]string `json:"field_errors,omitempty"`
	RequestID string            `json:"request_id"`
}

func mapDomainError(err error) (status int, code string) {
	switch {
	case err == domain.ErrNotFound:
		return http.StatusNotFound, "NOT_FOUND"
	case err == domain.ErrAlreadyExists:
		return http.StatusConflict, "ALREADY_EXISTS"
	case err == domain.ErrDuplicateAsset:
		return http.StatusConflict, "DUPLICATE_ASSET"
	case err == domain.ErrInvalidArgument:
		return http.StatusBadRequest, "INVALID_ARGUMENT"
	case err == domain.ErrPermissionDenied:
		return http.StatusForbidden, "PERMISSION_DENIED"
	case err == domain.ErrUnauthorized:
		return http.StatusUnauthorized, "UNAUTHORIZED"
	case err == domain.ErrConflict:
		return http.StatusConflict, "CONFLICT"
	case err == domain.ErrPreconditionFailed:
		return http.StatusPreconditionFailed, "PRECONDITION_FAILED"
	case err == domain.ErrUnsupported:
		return http.StatusUnprocessableEntity, "UNSUPPORTED"
	case err == domain.ErrMissingSource:
		return http.StatusBadRequest, "MISSING_SOURCE"
	case err == domain.ErrExpiredAuthorization:
		return http.StatusBadRequest, "EXPIRED_AUTHORIZATION"
	case err == domain.ErrInvalidTransition:
		return http.StatusConflict, "INVALID_TRANSITION"
	case err == domain.ErrUnconfirmedSource:
		return http.StatusBadRequest, "UNCONFIRMED_SOURCE"
	default:
		return http.StatusInternalServerError, "INTERNAL_ERROR"
	}
}

func respondError(c *gin.Context, err error) {
	status, code := mapDomainError(err)
	rid := c.GetString("request_id")
	if rid == "" {
		rid = c.GetString("X-Request-ID")
	}
	c.JSON(status, ErrorResp{
		Code:      code,
		Message:   err.Error(),
		RequestID: rid,
	})
}

type PaginatedResp[T any] struct {
	Items []T   `json:"items"`
	Total int64 `json:"total"`
	Page  int   `json:"page"`
	Size  int   `json:"size"`
}

type OKResp struct {
	Message string `json:"message"`
}
