package main

import (
	"context"
	"errors"
	"fmt"
	"github.com/NeF2le/wb_tech_orders/common/logger"
	"github.com/NeF2le/wb_tech_orders/common/postgres"
	"github.com/NeF2le/wb_tech_orders/common/redis"
	"github.com/NeF2le/wb_tech_orders/orders_service/internal/config"
	"github.com/NeF2le/wb_tech_orders/orders_service/internal/delivery/handlers"
	"github.com/NeF2le/wb_tech_orders/orders_service/internal/delivery/middlewares"
	"github.com/NeF2le/wb_tech_orders/orders_service/internal/ports/adapters/cache"
	"github.com/NeF2le/wb_tech_orders/orders_service/internal/ports/adapters/storage"
	"github.com/NeF2le/wb_tech_orders/orders_service/internal/service"
	"github.com/gin-gonic/gin"
	"log"
	"log/slog"
	"net/http"
	"os/signal"
	"syscall"
)

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	cfg, err := config.New()
	if err != nil {
		log.Fatal(err)
	}

	ctx = logger.New(ctx)
	ctx = context.WithValue(ctx, logger.KeyForLogLevel, cfg.LogLevel)

	postgresPool, err := postgres.NewPostgresClient(ctx, &cfg.Postgres)
	if err != nil {
		log.Fatal(err)
	}

	err = postgres.Migrate(ctx, &cfg.Postgres, cfg.OrdersService.MigrationsPath)
	if err != nil {
		log.Fatal(err)
	}

	redisClient, err := redis.NewRedisClient(ctx, &cfg.Redis, cfg.OrdersService.RedisDB)
	if err != nil {
		log.Fatal(err)
	}

	postgresRepository := storage.NewPostgresAdapter(postgresPool)
	redisRepository := cache.NewRedisAdapter(redisClient)

	ordersService := service.NewOrderService(
		postgresRepository,
		redisRepository)
	orderServiceHandler := handlers.NewOrdersServiceHandler(ordersService)

	router := gin.New()
	router.Use(middlewares.LoggingMiddleware())

	router.GET("/order/:order_uid", orderServiceHandler.GetOrder)

	addr := fmt.Sprintf("%s:%d", cfg.OrdersService.Host, cfg.OrdersService.Port)
	srv := http.Server{
		Addr:         addr,
		Handler:      router,
		ReadTimeout:  cfg.OrdersService.ReadTimeout,
		WriteTimeout: cfg.OrdersService.WriteTimeout,
		IdleTimeout:  cfg.OrdersService.ShutdownTimeout,
	}

	go func() {
		if err = ordersService.PrewarmOrdersToCache(ctx); err != nil {
			logger.GetLoggerFromCtx(ctx).Error(ctx, "Failed to prewarm orders to cache", logger.Err(err))
		} else {
			logger.GetLoggerFromCtx(ctx).Info(ctx, "Successfully prewarm orders to cache")
		}

		logger.GetLoggerFromCtx(ctx).Info(ctx, "Starting server on address", slog.String("address", addr))
		if err = srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			logger.GetLoggerFromCtx(ctx).Error(ctx, "Error starting server", logger.Err(err))
		}
	}()

	<-ctx.Done()

	shutdownCtx, cancel := context.WithTimeout(context.Background(), cfg.OrdersService.ShutdownTimeout)
	defer cancel()

	if err = ordersService.ClearOrdersFromCache(shutdownCtx); err != nil {
		logger.GetLoggerFromCtx(ctx).Error(ctx, "Error clearing orders from cache", logger.Err(err))
	} else {
		logger.GetLoggerFromCtx(ctx).Info(ctx, "Successfully clear orders from cache")
	}

	if err = srv.Shutdown(shutdownCtx); err != nil {
		logger.GetLoggerFromCtx(ctx).Error(ctx, "Error shutting down server")
	} else {
		logger.GetLoggerFromCtx(ctx).Info(ctx, "Server gracefully stopped")
	}
}
