package storage

import (
	"context"
	"fmt"
	sq "github.com/Masterminds/squirrel"
	"github.com/NeF2le/wb_tech_orders/common/models"
	"github.com/jackc/pgx/v5/pgxpool"
)

type PostgresAdapter struct {
	pool *pgxpool.Pool
}

func NewPostgresAdapter(pool *pgxpool.Pool) *PostgresAdapter {
	return &PostgresAdapter{pool: pool}
}

func (p *PostgresAdapter) CreateOrder(ctx context.Context, order *models.Order) (string, error) {
	sql, args, err := sq.
		Insert("orders.orders").
		Columns(
			"order_uid", "track_number", "entry", "locale", "internal_signature", "customer_id",
			"delivery_service", "shardkey", "sm_id", "date_created", "oof_shard",
		).
		Values(
			order.OrderUID, order.TrackNumber, order.Entry, order.Locale, order.InternalSignature, order.CustomerID,
			order.DeliveryService, order.ShardKey, order.SmID, order.DateCreated, order.OofShard,
		).
		PlaceholderFormat(sq.Dollar).
		Suffix("RETURNING id").ToSql()

	if err != nil {
		return "", fmt.Errorf("error building sql: %w", err)
	}

	var orderID string
	err = p.pool.QueryRow(ctx, sql, args...).Scan(&orderID)
	if err != nil {
		return "", fmt.Errorf("error inserting order: %w", err)
	}

	err = p.createPayment(ctx, &order.Payment, orderID)
	if err != nil {
		return "", fmt.Errorf("error creating payment: %w", err)
	}

	err = p.createDelivery(ctx, &order.Delivery, orderID)
	if err != nil {
		return "", fmt.Errorf("error creating delivery: %w", err)
	}

	for _, item := range order.Items {
		err = p.createOrderItem(ctx, &item, orderID)
		if err != nil {
			return "", fmt.Errorf("error creating order item: %w", err)
		}
	}

	return orderID, nil
}

func (p *PostgresAdapter) createPayment(ctx context.Context, payment *models.Payment, orderID string) error {
	sql, args, err := sq.
		Insert("orders.payments").
		Columns(
			"transaction", "request_id", "currency", "provider", "amount",
			"payment_dt", "bank", "delivery_cost", "goods_total", "custom_fee", "order_id",
		).
		Values(
			payment.Transaction, payment.RequestID, payment.Currency, payment.Provider, payment.Amount,
			payment.PaymentDT, payment.Bank, payment.DeliveryCost, payment.GoodsTotal, payment.CustomFee, orderID,
		).
		PlaceholderFormat(sq.Dollar).
		ToSql()

	if err != nil {
		return fmt.Errorf("error building sql: %w", err)
	}

	_, err = p.pool.Exec(ctx, sql, args...)
	if err != nil {
		return fmt.Errorf("error inserting payment: %w", err)
	}

	return nil
}

func (p *PostgresAdapter) createOrderItem(ctx context.Context, item *models.Item, orderID string) error {
	sql, args, err := sq.
		Insert("orders.order_items").
		Columns(
			"order_id", "track_number", "price", "rid", "name",
			"sale", "size", "total_price", "nm_id", "brand",
			"status", "chrt_id",
		).
		Values(
			orderID, item.TrackNumber, item.Price, item.Rid, item.Name,
			item.Sale, item.Size, item.TotalPrice, item.NmID, item.Brand,
			item.Status, item.ChrtID,
		).
		PlaceholderFormat(sq.Dollar).
		ToSql()

	if err != nil {
		return fmt.Errorf("error building sql for order_item: %w", err)
	}

	_, err = p.pool.Exec(ctx, sql, args...)
	if err != nil {
		return fmt.Errorf("error inserting order_item: %w", err)
	}

	return nil
}

func (p *PostgresAdapter) createDelivery(ctx context.Context, delivery *models.Delivery, orderID string) error {
	sql, args, err := sq.
		Insert("orders.deliveries").
		Columns(
			"order_id", "name", "phone", "zip", "city",
			"address", "region", "email",
		).
		Values(
			orderID, delivery.Name, delivery.Phone, delivery.Zip, delivery.City,
			delivery.Address, delivery.Region, delivery.Email,
		).
		PlaceholderFormat(sq.Dollar).
		ToSql()

	if err != nil {
		return fmt.Errorf("error building sql for delivery: %w", err)
	}

	_, err = p.pool.Exec(ctx, sql, args...)
	if err != nil {
		return fmt.Errorf("error inserting delivery: %w", err)
	}

	return nil
}
