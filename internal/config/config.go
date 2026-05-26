package config

import (
	"strings"
	"time"

	"github.com/spf13/viper"
	"github.com/subosito/gotenv"
)

type Config struct {
	HTTPAddr                 string
	WindowSize               time.Duration
	FutureTolerance          time.Duration
	RefreshInterval          time.Duration
	MaxCachedTop             int
	DefaultLimit             int
	MaxLimit                 int
	PerActorQueryLimit       int64
	AnonymousActorQueryLimit int64
	RabbitMQ                 RabbitMQConfig
}

type RabbitMQConfig struct {
	URL          string
	Exchange     string
	Queue        string
	RoutingKey   string
	Prefetch     int
	ReconnectMin time.Duration
}

func Load() (Config, error) {
	_ = gotenv.Load()

	v := viper.New()
	SetDefaults(v)
	v.SetEnvKeyReplacer(strings.NewReplacer(".", "_"))
	v.AutomaticEnv()
	return LoadFrom(v)
}

func SetDefaults(v *viper.Viper) {
	v.SetDefault("http.addr", ":8080")
	v.SetDefault("rabbitmq.url", "")
	v.SetDefault("rabbitmq.exchange", "search.events")
	v.SetDefault("rabbitmq.queue", "top-req-service.search-events")
	v.SetDefault("rabbitmq.routing_key", "search.query.created")
	v.SetDefault("rabbitmq.prefetch", 100)
	v.SetDefault("rabbitmq.reconnect_min", "1s")
	v.SetDefault("top.window_size", "5m")
	v.SetDefault("top.future_tolerance", "10s")
	v.SetDefault("top.refresh_interval", "1s")
	v.SetDefault("top.max_cached_top", 1000)
	v.SetDefault("top.default_limit", 10)
	v.SetDefault("top.max_limit", 1000)
	v.SetDefault("top.per_actor_query_limit", 3)
	v.SetDefault("top.anonymous_actor_query_limit", 1)
}

func LoadFrom(v *viper.Viper) (Config, error) {
	cfg := Config{
		HTTPAddr:                 v.GetString("http.addr"),
		WindowSize:               v.GetDuration("top.window_size"),
		FutureTolerance:          v.GetDuration("top.future_tolerance"),
		RefreshInterval:          v.GetDuration("top.refresh_interval"),
		MaxCachedTop:             v.GetInt("top.max_cached_top"),
		DefaultLimit:             v.GetInt("top.default_limit"),
		MaxLimit:                 v.GetInt("top.max_limit"),
		PerActorQueryLimit:       v.GetInt64("top.per_actor_query_limit"),
		AnonymousActorQueryLimit: v.GetInt64("top.anonymous_actor_query_limit"),
		RabbitMQ: RabbitMQConfig{
			URL:          v.GetString("rabbitmq.url"),
			Exchange:     v.GetString("rabbitmq.exchange"),
			Queue:        v.GetString("rabbitmq.queue"),
			RoutingKey:   v.GetString("rabbitmq.routing_key"),
			Prefetch:     v.GetInt("rabbitmq.prefetch"),
			ReconnectMin: v.GetDuration("rabbitmq.reconnect_min"),
		},
	}

	if err := NewValidator().Validate(cfg); err != nil {
		return Config{}, err
	}
	return cfg, nil
}
