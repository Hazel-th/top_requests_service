package rabbitmq

import (
	"errors"
	"fmt"
	"strings"
	"time"
)

type PayloadValidator struct{}

func NewPayloadValidator() PayloadValidator {
	return PayloadValidator{}
}

func (v PayloadValidator) Validate(payload searchEventPayload) (time.Time, error) {
	if payload.SchemaVersion == 0 {
		return time.Time{}, errors.New("schema_version is required")
	}
	if payload.SchemaVersion != supportedSchemaVersion {
		return time.Time{}, fmt.Errorf("unsupported schema_version: %d", payload.SchemaVersion)
	}
	if strings.TrimSpace(payload.EventID) == "" {
		return time.Time{}, errors.New("event_id is required")
	}
	if strings.TrimSpace(payload.Query) == "" {
		return time.Time{}, errors.New("query is required")
	}
	if payload.OccurredAt == "" {
		return time.Time{}, errors.New("occurred_at is required")
	}

	occurredAt, err := time.Parse(time.RFC3339Nano, payload.OccurredAt)
	if err != nil {
		return time.Time{}, fmt.Errorf("invalid occurred_at: %w", err)
	}

	return occurredAt, nil
}
