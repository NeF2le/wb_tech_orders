package main

import (
	"context"
	"encoding/json"
	"github.com/NeF2le/wb_tech_orders/common/kafka"
	"github.com/NeF2le/wb_tech_orders/common/logger"
	"github.com/NeF2le/wb_tech_orders/common/models"
	"github.com/NeF2le/wb_tech_orders/orders_provider/internal/config"
	"github.com/NeF2le/wb_tech_orders/orders_provider/internal/provider"
	"log"
	"os"
)

func main() {
	cfg, err := config.New()
	if err != nil {
		log.Fatal(err)
	}

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	ctx = logger.New(ctx)
	ctx = context.WithValue(ctx, logger.KeyForLogLevel, cfg.LogLevel)

	kafkaWriter := kafka.NewWriter(ctx, &cfg.KafkaProvider, cfg.OrdersService.KafkaTopic)
	defer kafkaWriter.Close()

	kafkaProvider := provider.NewKafkaProviderAdapter(kafkaWriter)
	data, err := os.ReadFile("sample-order.json")
	if err != nil {
		log.Fatal(err)
	}

	var order *models.Order
	if err = json.Unmarshal(data, &order); err != nil {
		log.Fatal(err)
	}

	if err = kafkaProvider.Provide(ctx, order); err != nil {
		log.Fatal(err)
	}
}
