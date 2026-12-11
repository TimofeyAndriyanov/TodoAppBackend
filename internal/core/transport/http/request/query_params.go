package core_http_request

import (
	"fmt"
	"net/http"
	"strconv"
	"time"
	"uuid"

	core_errors "github.com/TimofeyAndriyanov/TodoAppBackend/internal/core/errors"
)

func GetIntQueryParam(r *http.Request, key string) (*int, error) {
	param := r.URL.Query().Get(key)

	if param == "" {
		return nil, nil
	}

	val, err := strconv.Atoi(param)

	if err != nil {
		return nil, fmt.Errorf(
			"param='%s' by key='%s' not a valid integer: %v: %w",
			param,
			key,
			err,
			core_errors.ErrInvalidArgument,
		)
	}

	return &val, nil
}

func GetUuidQueryParam(r *http.Request, key string) (uuid.UUID, error) {
	param := r.URL.Query().Get(key)

	if param == "" {
		return uuid.Nil(), nil
	}

	val, err := uuid.Parse(param)

	if err != nil {
		return uuid.Nil(), fmt.Errorf(
			"param='%s' by key='%s' not a valid uuid: %v: %w",
			param,
			key,
			err,
			core_errors.ErrInvalidArgument,
		)
	}

	return val, nil
}

func GetDateQueryParam(r *http.Request, key string) (*time.Time, error) {
	param := r.URL.Query().Get(key)

	if param == "" {
		return nil, nil
	}

	val, err := time.Parse("2006-01-02", param)

	if err != nil {
		return nil, fmt.Errorf(
			"param='%s' by key='%s' not a valid date: %v: %w",
			param,
			key,
			err,
			core_errors.ErrInvalidArgument,
		)
	}

	return &val, nil
}
