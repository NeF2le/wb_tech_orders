package provider

import (
	"context"
	"encoding/json"
	"github.com/NeF2le/wb_tech_orders/common/models"
	"github.com/segmentio/kafka-go"
)

type KafkaProviderAdapter struct {
	kafkaWriter *kafka.Writer
}

func NewKafkaProviderAdapter(kafkaProvider *kafka.Writer) *KafkaProviderAdapter {
	return &KafkaProviderAdapter{kafkaWriter: kafkaProvider}
}

func (p *KafkaProviderAdapter) Provide(ctx context.Context, order *models.Order) error {
	jsonOrder, err := json.Marshal(order)
	if err != nil {
		return err
	}

	m := &kafka.Message{Value: jsonOrder}

	if err = p.kafkaWriter.WriteMessages(ctx, *m); err != nil {
		return err
	}

	return nil
}
