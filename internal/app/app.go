package app

import (
	"context"
	"log/slog"
	"net"
	"net/http"
	"os"
	"time"

	"go.uber.org/fx"

	broker "top_req_service/internal/broker/rabbitmq"
	"top_req_service/internal/config"
	rabbitconsumer "top_req_service/internal/consumer/rabbitmq"
	"top_req_service/internal/httpapi"
	"top_req_service/internal/top"
)

func New() *fx.App {
	return fx.New(
		fx.NopLogger,
		fx.Provide(
			config.Load,
			newLogger,
			newWindowStore,
			top.NewStopList,
			top.NewTopCache,
			top.NewRanker,
			newNowFunc,
			newTopService,
			newSnapshotRefresher,
			newHTTPHandler,
			newHTTPServer,
			newRabbitMQConnectionFactory,
			newRabbitMQConsumer,
		),
		fx.Invoke(registerHTTPServer),
		fx.Invoke(registerSnapshotRefresher),
		fx.Invoke(registerRabbitMQConsumer),
	)
}

func newLogger() *slog.Logger {
	return slog.New(slog.NewJSONHandler(os.Stdout, nil))
}

func newNowFunc() top.NowFunc {
	return time.Now
}

func newWindowStore(cfg config.Config) *top.WindowStore {
	return top.NewWindowStoreWithLimits(
		cfg.WindowSize,
		cfg.FutureTolerance,
		cfg.PerActorQueryLimit,
		cfg.AnonymousActorQueryLimit,
	)
}

func newTopService(window *top.WindowStore, cache *top.TopCache, now top.NowFunc) *top.Service {
	return top.NewService(window, cache, now)
}

func newSnapshotRefresher(cfg config.Config, window *top.WindowStore, ranker *top.Ranker, cache *top.TopCache, stopList *top.StopList, now top.NowFunc) *top.SnapshotRefresher {
	return top.NewSnapshotRefresher(window, ranker, cache, stopList, cfg.MaxCachedTop, now)
}

func newHTTPHandler(cfg config.Config, service *top.Service, stopList *top.StopList) *httpapi.Handler {
	return httpapi.NewHandler(service, stopList, int(cfg.WindowSize.Seconds()), cfg.DefaultLimit, cfg.MaxLimit)
}

func newHTTPServer(cfg config.Config, handler *httpapi.Handler) *http.Server {
	return &http.Server{
		Addr:              cfg.HTTPAddr,
		Handler:           handler.Routes(),
		ReadHeaderTimeout: 5 * time.Second,
	}
}

func newRabbitMQConnectionFactory(cfg config.Config) (broker.ConnectionFactory, error) {
	return broker.NewConnectionFactory(cfg.RabbitMQ.URL)
}

func newRabbitMQConsumer(cfg config.Config, connectionFactory broker.ConnectionFactory, service *top.Service, logger *slog.Logger) *rabbitconsumer.Consumer {
	return rabbitconsumer.NewConsumer(cfg.RabbitMQ, connectionFactory, service, logger)
}

func registerHTTPServer(lc fx.Lifecycle, server *http.Server, logger *slog.Logger) {
	var listener net.Listener

	lc.Append(fx.Hook{
		OnStart: func(ctx context.Context) error {
			var err error
			listener, err = net.Listen("tcp", server.Addr)
			if err != nil {
				return err
			}

			go func() {
				logger.Info("http server started", "addr", listener.Addr().String())
				if err := server.Serve(listener); err != nil && err != http.ErrServerClosed {
					logger.Error("http server stopped unexpectedly", "error", err)
				}
			}()

			return nil
		},
		OnStop: func(ctx context.Context) error {
			return server.Shutdown(ctx)
		},
	})
}

func registerSnapshotRefresher(lc fx.Lifecycle, cfg config.Config, refresher *top.SnapshotRefresher) {
	var task *backgroundTask

	lc.Append(fx.Hook{
		OnStart: func(ctx context.Context) error {
			task = startBackgroundTask(func(runCtx context.Context) {
				refresher.Run(runCtx, cfg.RefreshInterval)
			})
			return nil
		},
		OnStop: func(ctx context.Context) error {
			if task == nil {
				return nil
			}
			return task.Stop(ctx)
		},
	})
}

func registerRabbitMQConsumer(lc fx.Lifecycle, consumer *rabbitconsumer.Consumer) {
	var task *backgroundTask

	lc.Append(fx.Hook{
		OnStart: func(ctx context.Context) error {
			task = startBackgroundTask(consumer.Run)
			return nil
		},
		OnStop: func(ctx context.Context) error {
			if task == nil {
				return nil
			}
			return task.Stop(ctx)
		},
	})
}
