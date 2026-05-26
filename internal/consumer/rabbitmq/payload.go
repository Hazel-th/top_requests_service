package rabbitmq

import (
	"encoding/json"
	"strings"

	"top_req_service/internal/domain"
)

const supportedSchemaVersion = 1

type searchEventPayload struct {
	SchemaVersion int          `json:"schema_version"`
	EventID       string       `json:"event_id"`
	Query         string       `json:"query"`
	OccurredAt    string       `json:"occurred_at"`
	Actor         actorPayload `json:"actor"`
	Source        string       `json:"source"`
	IsBot         bool         `json:"is_bot"`
}

type actorPayload struct {
	UserIDHash    string `json:"user_id_hash"`
	SessionIDHash string `json:"session_id_hash"`
	IPHash        string `json:"ip_hash"`
}

func DecodeSearchEvent(body []byte) (domain.SearchEvent, error) {
	var payload searchEventPayload
	if err := json.Unmarshal(body, &payload); err != nil {
		return domain.SearchEvent{}, err
	}

	occurredAt, err := NewPayloadValidator().Validate(payload)
	if err != nil {
		return domain.SearchEvent{}, err
	}

	return domain.SearchEvent{
		EventID:    strings.TrimSpace(payload.EventID),
		Query:      payload.Query,
		OccurredAt: occurredAt,
		Actor: domain.Actor{
			UserIDHash:    strings.TrimSpace(payload.Actor.UserIDHash),
			SessionIDHash: strings.TrimSpace(payload.Actor.SessionIDHash),
			IPHash:        strings.TrimSpace(payload.Actor.IPHash),
		},
		Source: strings.TrimSpace(payload.Source),
		IsBot:  payload.IsBot,
	}, nil
}
