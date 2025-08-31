package main

import (
	"context"
	"github.com/NeF2le/wb_tech_orders/common/kafka"
	"github.com/NeF2le/wb_tech_orders/common/logger"
	"github.com/NeF2le/wb_tech_orders/common/postgres"
	"github.com/NeF2le/wb_tech_orders/orders_consumer/internal/config"
	"github.com/NeF2le/wb_tech_orders/orders_consumer/internal/consumer"
	"github.com/NeF2le/wb_tech_orders/orders_consumer/internal/ports/adapters/storage"
	"log"
	"os/signal"
	"syscall"
)

func main() {
	ctx, cancel := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer cancel()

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
	postgresRepository := storage.NewPostgresAdapter(postgresPool)

	kafkaReader := kafka.NewReader(ctx, &cfg.KafkaConsumer, cfg.OrdersService.KafkaTopic, cfg.OrdersService.KafkaGroup)
	defer kafkaReader.Close()

	kafkaConsumer := consumer.NewKafkaConsumerAdapter(kafkaReader, postgresRepository)

	go func() {
		<-ctx.Done()
		cancel()
	}()

	kafkaConsumer.ConsumeOrder(ctx, cfg.KafkaConsumer.MaxWorkers)
}
