package apierr

import (
	"context"
	"log/slog"
	"net/http"
	"slices"

	"github.com/danielgtaylor/huma/v2"

	"github.com/m7medvision/falsefloor/internal/entity"
)

func Problem(ctx context.Context, l *slog.Logger, err error, op string) error {
	kind := entity.KindOf(err)
	if level, ok := kind.LogLevel(); ok && l != nil {
		l.Log(ctx, level, "restapi - "+op, "error", err)
	}

	return huma.NewError(status(kind), entity.Message(err))
}

func status(k entity.Kind) int {
	switch k {
	case entity.KindInvalid:
		return http.StatusUnprocessableEntity
	case entity.KindUnauthenticated:
		return http.StatusUnauthorized
	case entity.KindForbidden:
		return http.StatusForbidden
	case entity.KindNotFound:
		return http.StatusNotFound
	case entity.KindExists, entity.KindConflict:
		return http.StatusConflict
	case entity.KindUnavailable:
		return http.StatusServiceUnavailable
	case entity.KindUpstream:
		return http.StatusBadGateway
	case entity.KindNotImplemented:
		return http.StatusNotImplemented
	case entity.KindRateLimited:
		return http.StatusTooManyRequests
	case entity.KindInternal:
	}

	return http.StatusInternalServerError
}

func CommandErrors(statuses ...int) []int {
	return errorList(slices.Concat(statuses, []int{http.StatusConflict, http.StatusServiceUnavailable}))
}

func QueryErrors(statuses ...int) []int {
	return errorList(statuses)
}

func errorList(statuses []int) []int {
	statuses = append(statuses, http.StatusInternalServerError)
	slices.Sort(statuses)

	return slices.Compact(statuses)
}
