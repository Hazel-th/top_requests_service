package main

import (
	"context"
	"flag"
	"fmt"
	"os"
	"time"

	"github.com/subosito/gotenv"

	"top_req_service/internal/checker"
)

func main() {
	_ = gotenv.Load()

	cfg := checker.Config{}
	loadCfg := checker.LoadConfig{}
	sendOnly := false

	flag.StringVar(&cfg.APIURL, "api-url", envOrDefault("TOP_REQ_API_URL", "http://localhost:8080"), "service HTTP API URL")
	flag.StringVar(&cfg.RabbitURL, "rabbit-url", envOrDefault("RABBITMQ_MANAGEMENT_URL", "http://localhost:15672"), "RabbitMQ management API URL")
	flag.StringVar(&cfg.RabbitUser, "rabbit-user", envOrDefault("RABBITMQ_DEFAULT_USER", "top_req_service"), "RabbitMQ management username")
	flag.StringVar(&cfg.RabbitPassword, "rabbit-pass", envOrDefault("RABBITMQ_DEFAULT_PASS", "change-this-local-password"), "RabbitMQ management password")
	flag.StringVar(&cfg.RabbitExchange, "exchange", envOrDefault("RABBITMQ_EXCHANGE", "search.events"), "RabbitMQ exchange")
	flag.StringVar(&cfg.RoutingKey, "routing-key", envOrDefault("RABBITMQ_ROUTING_KEY", "search.query.created"), "RabbitMQ routing key")
	flag.StringVar(&cfg.Query, "query", "", "query to publish; default is a unique generated query")
	flag.DurationVar(&cfg.Timeout, "timeout", 5*time.Second, "timeout for each verification step")
	flag.BoolVar(&sendOnly, "send-only", false, "send load events to RabbitMQ and skip smoke checks")
	flag.IntVar(&loadCfg.Events, "events", 1000, "number of load events to send in send-only mode")
	flag.IntVar(&loadCfg.Concurrency, "concurrency", 10, "parallel publishers in send-only mode")
	flag.StringVar(&loadCfg.QueryPrefix, "query-prefix", "load-query", "query prefix for generated load events")
	flag.IntVar(&loadCfg.QueryCount, "query-count", 100, "number of distinct generated queries in send-only mode")
	flag.Parse()

	runner := checker.NewRunner(cfg, os.Stdout)
	if sendOnly {
		result, err := runner.SendLoad(context.Background(), loadCfg)
		if err != nil {
			fmt.Fprintf(os.Stderr, "[fail] sent=%d failed=%d duration=%s error=%v\n", result.Sent, result.Failed, result.Duration.Round(time.Millisecond), err)
			os.Exit(1)
		}
		rate := float64(result.Sent) / result.Duration.Seconds()
		fmt.Printf("[ok] sent=%d failed=%d duration=%s rate=%.1f events/sec\n", result.Sent, result.Failed, result.Duration.Round(time.Millisecond), rate)
		return
	}

	if err := runner.Run(context.Background()); err != nil {
		fmt.Fprintf(os.Stderr, "[fail] %v\n", err)
		os.Exit(1)
	}
}

func envOrDefault(key, fallback string) string {
	value := os.Getenv(key)
	if value == "" {
		return fallback
	}
	return value
}
