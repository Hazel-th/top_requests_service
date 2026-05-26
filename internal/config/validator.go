package config

import (
	"errors"
	"strings"
)

type Validator struct{}

func NewValidator() Validator {
	return Validator{}
}

func (v Validator) Validate(cfg Config) error {
	if strings.TrimSpace(cfg.HTTPAddr) == "" {
		return errors.New("http address is required")
	}
	if cfg.WindowSize <= 0 {
		return errors.New("top window size must be positive")
	}
	if cfg.FutureTolerance < 0 {
		return errors.New("future tolerance cannot be negative")
	}
	if cfg.RefreshInterval <= 0 {
		return errors.New("refresh interval must be positive")
	}
	if cfg.MaxCachedTop <= 0 {
		return errors.New("max cached top must be positive")
	}
	if cfg.DefaultLimit <= 0 {
		return errors.New("default limit must be positive")
	}
	if cfg.MaxLimit <= 0 || cfg.MaxLimit > cfg.MaxCachedTop {
		return errors.New("max limit must be positive and no larger than max cached top")
	}
	if cfg.DefaultLimit > cfg.MaxLimit {
		return errors.New("default limit cannot exceed max limit")
	}
	if cfg.PerActorQueryLimit <= 0 {
		return errors.New("per actor query limit must be positive")
	}
	if cfg.AnonymousActorQueryLimit <= 0 {
		return errors.New("anonymous actor query limit must be positive")
	}
	if strings.TrimSpace(cfg.RabbitMQ.URL) == "" {
		return errors.New("rabbitmq url is required")
	}
	if strings.TrimSpace(cfg.RabbitMQ.Exchange) == "" {
		return errors.New("rabbitmq exchange is required")
	}
	if strings.TrimSpace(cfg.RabbitMQ.Queue) == "" {
		return errors.New("rabbitmq queue is required")
	}
	if strings.TrimSpace(cfg.RabbitMQ.RoutingKey) == "" {
		return errors.New("rabbitmq routing key is required")
	}
	if cfg.RabbitMQ.Prefetch < 0 {
		return errors.New("rabbitmq prefetch cannot be negative")
	}
	if cfg.RabbitMQ.ReconnectMin <= 0 {
		return errors.New("rabbitmq reconnect interval must be positive")
	}
	return nil
}
