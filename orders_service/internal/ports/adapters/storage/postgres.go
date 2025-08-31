package storage

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	sq "github.com/Masterminds/squirrel"
	errs "github.com/NeF2le/wb_tech_orders/common/errors"
	"github.com/NeF2le/wb_tech_orders/common/models"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type PostgresAdapter struct {
	pool *pgxpool.Pool
}

func NewPostgresAdapter(pool *pgxpool.Pool) *PostgresAdapter {
	return &PostgresAdapter{pool: pool}
}

func (p *PostgresAdapter) baseOrdersQuery() sq.SelectBuilder {
	return sq.
		Select("row_to_json(o) AS order").
		FromSelect(
			sq.
				Select(
					"o.*",
					"row_to_json(p.*) AS payment",
					"row_to_json(d.*) AS delivery",
					"(SELECT json_agg(i.*) FROM orders.order_items i WHERE i.order_id = o.id) AS items",
				).
				From("orders.orders o").
				LeftJoin("orders.payments p ON p.order_id = o.id").
				LeftJoin("orders.deliveries d ON d.order_id = o.id"),
			"o",
		).
		PlaceholderFormat(sq.Dollar)
}

func (p *PostgresAdapter) GetOrder(ctx context.Context, orderID string) (*models.Order, error) {
	sql, args, err := p.baseOrdersQuery().Where(sq.Eq{"order_uid": orderID}).ToSql()
	if err != nil {
		return nil, fmt.Errorf("error building sql: %w", err)
	}

	var raw []byte
	err = p.pool.QueryRow(ctx, sql, args...).Scan(&raw)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, errs.ErrOrderNotFound
		}
		return nil, fmt.Errorf("error scanning order: %w", err)
	}

	var order models.Order
	if err = json.Unmarshal(raw, &order); err != nil {
		return nil, fmt.Errorf("error unmarshalling order: %w", err)
	}

	return &order, nil
}

func (p *PostgresAdapter) GetOrders(ctx context.Context) ([]*models.Order, error) {
	sql, args, err := p.baseOrdersQuery().ToSql()

	if err != nil {
		return nil, fmt.Errorf("error building sql: %w", err)
	}

	rows, err := p.pool.Query(ctx, sql, args...)
	if err != nil {
		return nil, fmt.Errorf("error querying rows: %w", err)
	}
	defer rows.Close()

	var orders []*models.Order
	for rows.Next() {
		var raw []byte
		if err = rows.Scan(&raw); err != nil {
			return nil, fmt.Errorf("error scanning row: %w", err)
		}

		var o models.Order
		if err = json.Unmarshal(raw, &o); err != nil {
			return nil, fmt.Errorf("error unmarshalling row: %w", err)
		}
		orders = append(orders, &o)
	}

	if err = rows.Err(); err != nil {
		return nil, fmt.Errorf("error scanning rows: %w", err)
	}

	return orders, nil
}
