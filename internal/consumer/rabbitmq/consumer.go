package rabbitmq

import (
	"context"
	"log/slog"
	"time"

	amqp "github.com/rabbitmq/amqp091-go"

	broker "top_req_service/internal/broker/rabbitmq"
	"top_req_service/internal/config"
	"top_req_service/internal/domain"
)

type EventSink interface {
	Add(domain.SearchEvent) bool
}

type Consumer struct {
	settings          config.RabbitMQConfig
	connectionFactory broker.ConnectionFactory
	eventSink         EventSink
	logger            *slog.Logger
}

func NewConsumer(settings config.RabbitMQConfig, connectionFactory broker.ConnectionFactory, eventSink EventSink, logger *slog.Logger) *Consumer {
	if logger == nil {
		logger = slog.Default()
	}

	return &Consumer{
		settings:          settings,
		connectionFactory: connectionFactory,
		eventSink:         eventSink,
		logger:            logger,
	}
}

func (c *Consumer) Run(ctx context.Context) {
	reconnectDelay := c.settings.ReconnectMin
	if reconnectDelay <= 0 {
		reconnectDelay = time.Second
	}

	for {
		if ctx.Err() != nil {
			return
		}

		err := c.consume(ctx)
		if ctx.Err() != nil {
			return
		}

		c.logger.Error("rabbitmq consumer stopped", "error", err)

		select {
		case <-ctx.Done():
			return
		case <-time.After(reconnectDelay):
		}
	}
}

func (c *Consumer) consume(ctx context.Context) error {
	connection, err := c.connectionFactory.Open()
	if err != nil {
		return err
	}
	defer connection.Close()

	channel, err := connection.Channel()
	if err != nil {
		return err
	}
	defer channel.Close()

	if c.settings.Prefetch > 0 {
		if err := channel.Qos(c.settings.Prefetch, 0, false); err != nil {
			return err
		}
	}

	if err := channel.ExchangeDeclare(c.settings.Exchange, "topic", true, false, false, false, nil); err != nil {
		return err
	}

	queue, err := channel.QueueDeclare(c.settings.Queue, true, false, false, false, nil)
	if err != nil {
		return err
	}

	if err := channel.QueueBind(queue.Name, c.settings.RoutingKey, c.settings.Exchange, false, nil); err != nil {
		return err
	}

	deliveries, err := channel.Consume(queue.Name, "", false, false, false, false, nil)
	if err != nil {
		return err
	}

	c.logger.Info(
		"rabbitmq consumer started",
		"queue", queue.Name,
		"exchange", c.settings.Exchange,
		"routing_key", c.settings.RoutingKey,
	)

	for {
		select {
		case <-ctx.Done():
			return nil
		case delivery, ok := <-deliveries:
			if !ok {
				return amqp.ErrClosed
			}
			c.handleDelivery(delivery)
		}
	}
}

func (c *Consumer) handleDelivery(delivery amqp.Delivery) {
	event, err := DecodeSearchEvent(delivery.Body)
	if err != nil {
		c.logger.Warn("invalid search event payload", "error", err)
		_ = delivery.Ack(false)
		return
	}

	accepted := c.eventSink.Add(event)
	if !accepted {
		c.logger.Debug("search event ignored", "query", event.Query, "occurred_at", event.OccurredAt)
	}

	_ = delivery.Ack(false)
}
