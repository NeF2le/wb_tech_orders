package consumer

import (
	"context"
	"encoding/json"
	"github.com/NeF2le/wb_tech_orders/common/logger"
	"github.com/NeF2le/wb_tech_orders/common/models"
	"github.com/NeF2le/wb_tech_orders/orders_consumer/internal/ports"
	"github.com/go-playground/validator/v10"
	"github.com/segmentio/kafka-go"
	"sync"
	"time"
)

type KafkaConsumerAdapter struct {
	kafkaConsumer *kafka.Reader
	storage       ports.StorageRepository
}

func NewKafkaConsumerAdapter(kafkaConsumer *kafka.Reader, storage ports.StorageRepository) *KafkaConsumerAdapter {
	return &KafkaConsumerAdapter{kafkaConsumer: kafkaConsumer, storage: storage}
}

func (k *KafkaConsumerAdapter) ConsumeOrder(ctx context.Context, maxWorkers int) {
	sem := make(chan struct{}, maxWorkers)
	wg := &sync.WaitGroup{}
	for {
		m, err := k.kafkaConsumer.FetchMessage(ctx)
		if err != nil {
			if ctx.Err() != nil {
				logger.GetLoggerFromCtx(ctx).Warn(ctx, "shutting down kafka consumer")
				break
			}

			logger.GetLoggerFromCtx(ctx).Warn(ctx, "unable to fetch kafka message", logger.Err(err))
			continue
		}

		wg.Add(1)
		go func(m kafka.Message) {
			defer wg.Done()

			sem <- struct{}{}
			defer func() { <-sem }()

			if err = k.handleMessage(ctx, &m); err == nil {
				commitCtx, cancelC := context.WithTimeout(context.Background(), 5*time.Second)
				if err = k.kafkaConsumer.CommitMessages(commitCtx, m); err != nil {
					logger.GetLoggerFromCtx(ctx).Error(ctx, "unable to commit message")
				}
				cancelC()
				logger.GetLoggerFromCtx(ctx).Info(ctx, "message committed")
			} else {
				logger.GetLoggerFromCtx(ctx).Warn(ctx, "unable to handle message", logger.Err(err))
			}
		}(m)
	}
	wg.Wait()
}

func (k *KafkaConsumerAdapter) handleMessage(ctx context.Context, m *kafka.Message) error {
	var order models.Order
	validate := validator.New()

	if err := json.Unmarshal(m.Value, &order); err != nil {
		return err
	}

	if err := validate.Struct(&order); err != nil {
		return err
	}

	if _, err := k.storage.CreateOrder(ctx, &order); err != nil {
		return err
	}

	return nil
}
