package rabbitmq

import (
	"errors"
	"strings"

	amqp "github.com/rabbitmq/amqp091-go"
)

type Connection interface {
	Channel() (*amqp.Channel, error)
	Close() error
}

type ConnectionFactory interface {
	Open() (Connection, error)
}

type AMQPConnectionFactory struct {
	brokerURL string
}

func NewConnectionFactory(brokerURL string) (*AMQPConnectionFactory, error) {
	if strings.TrimSpace(brokerURL) == "" {
		return nil, errors.New("rabbitmq url is required")
	}

	return &AMQPConnectionFactory{brokerURL: brokerURL}, nil
}

func (f *AMQPConnectionFactory) Open() (Connection, error) {
	return amqp.Dial(f.brokerURL)
}
