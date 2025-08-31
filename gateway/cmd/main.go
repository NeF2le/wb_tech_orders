package main

import (
	"context"
	"errors"
	"fmt"
	"github.com/NeF2le/wb_tech_orders/common/logger"
	"github.com/NeF2le/wb_tech_orders/gateway/internal/config"
	"github.com/NeF2le/wb_tech_orders/gateway/internal/delivery/handlers"
	"github.com/NeF2le/wb_tech_orders/gateway/internal/delivery/middlewares"
	"github.com/NeF2le/wb_tech_orders/gateway/internal/ports/adapters"
	"github.com/NeF2le/wb_tech_orders/gateway/internal/services"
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

	ctx = logger.New(ctx)

	cfg, err := config.New()
	if err != nil {
		log.Fatal(err)
	}

	ordersServiceAdapter := adapters.NewOrdersServiceAdapterHTTP(
		"http",
		cfg.OrdersService.Host,
		cfg.OrdersService.Port,
		cfg.OrdersService.Timeout,
	)

	ordersService := services.NewOrdersService(
		ordersServiceAdapter,
		cfg.OrdersService.Retries,
		cfg.OrdersService.BaseDelay,
	)

	ordersHandler := handlers.NewOrdersServiceHandler(ordersService)

	router := gin.New()
	router.Use(gin.Recovery())
	router.Use(middlewares.LoggingMiddleware())

	router.GET("/", func(c *gin.Context) {
		c.File("./web/index.html")
	})
	router.GET("/order/:order_uid", ordersHandler.GetOrder)

	addr := fmt.Sprintf(":%d", cfg.HTTPPort)
	srv := http.Server{
		Addr:    addr,
		Handler: router,
	}

	go func() {
		logger.GetLoggerFromCtx(ctx).Info(ctx, "Starting server on address", slog.String("address", addr))
		if err = srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			logger.GetLoggerFromCtx(ctx).Error(ctx, "Error starting server", logger.Err(err))
		}
	}()

	<-ctx.Done()

	shutdownCtx, cancel := context.WithTimeout(context.Background(), cfg.Gateway.ShutdownTimeout)
	defer cancel()

	if err = srv.Shutdown(shutdownCtx); err != nil {
		logger.GetLoggerFromCtx(ctx).Error(ctx, "Error shutting down server")
	} else {
		logger.GetLoggerFromCtx(ctx).Info(ctx, "Server gracefully stopped")
	}
}
