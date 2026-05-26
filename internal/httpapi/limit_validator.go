package httpapi

import (
	"errors"
	"strconv"
)

type LimitValidator struct {
	defaultLimit int
	maxLimit     int
}

func NewLimitValidator(defaultLimit, maxLimit int) LimitValidator {
	return LimitValidator{
		defaultLimit: defaultLimit,
		maxLimit:     maxLimit,
	}
}

func (v LimitValidator) Parse(raw string) (int, error) {
	if raw == "" {
		return v.defaultLimit, nil
	}

	limit, err := strconv.Atoi(raw)
	if err != nil {
		return 0, err
	}
	if limit < 1 || limit > v.maxLimit {
		return 0, errors.New("limit is outside allowed range")
	}

	return limit, nil
}
