package cache

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"github.com/NeF2le/wb_tech_orders/common/models"
	"github.com/redis/go-redis/v9"
)

type RedisAdapter struct {
	client *redis.Client
}

func NewRedisAdapter(client *redis.Client) *RedisAdapter {
	return &RedisAdapter{client: client}
}

func (r *RedisAdapter) SaveOrder(ctx context.Context, orderID string, payload []byte) error {
	key := fmt.Sprintf("orders:%s", orderID)
	result := r.client.Set(ctx, key, payload, 0)
	if result.Err() != nil {
		return fmt.Errorf("save order to cache: %w", result.Err())
	}
	return nil
}

func (r *RedisAdapter) GetOrder(ctx context.Context, orderID string) (*models.Order, error) {
	result := r.client.Get(ctx, orderID)
	if err := result.Err(); err != nil {
		if errors.Is(err, redis.Nil) {
			return nil, nil
		}
		return nil, err
	}

	var order models.Order
	if err := json.Unmarshal([]byte(result.Val()), &order); err != nil {
		return nil, err
	}

	return &order, nil
}

func (r *RedisAdapter) PrewarmOrders(ctx context.Context, orders []*models.Order) error {
	for _, order := range orders {
		payload, err := json.Marshal(order)
		if err != nil {
			return fmt.Errorf("error marshalling order: %w", err)
		}

		err = r.SaveOrder(ctx, order.OrderUID, payload)
		if err != nil {
			return err
		}
	}

	return nil
}

func (r *RedisAdapter) ClearOrders(ctx context.Context) error {
	iter := r.client.Scan(ctx, 0, "order:*", 0).Iterator()
	for iter.Next(ctx) {
		if err := r.client.Del(ctx, iter.Val()).Err(); err != nil {
			return fmt.Errorf("redis del %s: %w", iter.Val(), err)
		}
	}
	if err := iter.Err(); err != nil {
		return fmt.Errorf("error iterating redis: %w", err)
	}
	return nil
}
