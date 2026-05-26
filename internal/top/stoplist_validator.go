package top

import "errors"

const maxStopListQueryLength = 100

type StopListValidator struct{}

func NewStopListValidator() StopListValidator {
	return StopListValidator{}
}

func (v StopListValidator) NormalizeAndValidate(query string) (string, error) {
	normalized := NormalizeQuery(query)
	if normalized == "" {
		return "", errors.New("query is required")
	}
	if len([]rune(normalized)) > maxStopListQueryLength {
		return "", errors.New("query is too long")
	}
	return normalized, nil
}
