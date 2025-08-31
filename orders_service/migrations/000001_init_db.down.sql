ALTER TABLE IF EXISTS orders.deliveries DROP CONSTRAINT IF EXISTS fk_deliveries_order_id;
ALTER TABLE IF EXISTS orders.order_items DROP CONSTRAINT IF EXISTS fk_order_items_order_id;
ALTER TABLE IF EXISTS orders.payments DROP CONSTRAINT IF EXISTS fk_payments_order_id;

DROP TABLE IF EXISTS orders.payments;
DROP TABLE IF EXISTS orders.order_items;
DROP TABLE IF EXISTS orders.deliveries;
DROP TABLE IF EXISTS orders.orders;

DROP SCHEMA IF EXISTS orders;

DROP EXTENSION IF EXISTS "pgcrypto";

