create extension if not exists "pgcrypto";

CREATE SCHEMA IF NOT EXISTS orders;

CREATE TABLE IF NOT EXISTS orders.deliveries
(
    id uuid NOT NULL DEFAULT gen_random_uuid(),
    order_id uuid NOT NULL,
    name character varying(250) COLLATE pg_catalog."default" NOT NULL,
    phone character varying(20) COLLATE pg_catalog."default" NOT NULL,
    zip character varying(20) COLLATE pg_catalog."default" NOT NULL,
    city character varying(100) COLLATE pg_catalog."default" NOT NULL,
    address character varying(250) COLLATE pg_catalog."default" NOT NULL,
    region character varying(100) COLLATE pg_catalog."default" NOT NULL,
    email character varying(100) COLLATE pg_catalog."default" NOT NULL,
    CONSTRAINT deliveries_pkey PRIMARY KEY (id)
);

CREATE TABLE IF NOT EXISTS orders.order_items
(
    order_id uuid NOT NULL,
    track_number character varying(250) COLLATE pg_catalog."default" NOT NULL,
    price numeric(10, 2) NOT NULL,
    rid character varying(250) COLLATE pg_catalog."default" NOT NULL,
    name character varying(250) COLLATE pg_catalog."default" NOT NULL,
    sale integer NOT NULL,
    size character varying(250) COLLATE pg_catalog."default" NOT NULL,
    total_price numeric(10, 2) NOT NULL,
    nm_id integer NOT NULL,
    brand character varying(250) COLLATE pg_catalog."default" NOT NULL,
    status integer NOT NULL,
    chrt_id integer NOT NULL,
    item_id serial NOT NULL,
    CONSTRAINT order_items_pkey PRIMARY KEY (order_id, item_id)
);

CREATE TABLE IF NOT EXISTS orders.orders
(
    id uuid NOT NULL DEFAULT gen_random_uuid(),
    track_number character varying(250) COLLATE pg_catalog."default" NOT NULL,
    entry character varying(250) COLLATE pg_catalog."default" NOT NULL,
    locale character varying(2) COLLATE pg_catalog."default" NOT NULL,
    internal_signature character varying(250) COLLATE pg_catalog."default",
    customer_id character varying COLLATE pg_catalog."default" NOT NULL,
    delivery_service character varying(250) COLLATE pg_catalog."default" NOT NULL,
    shardkey character varying(250) COLLATE pg_catalog."default" NOT NULL,
    sm_id integer NOT NULL,
    date_created timestamp with time zone DEFAULT now(),
    order_uid character varying COLLATE pg_catalog."default" NOT NULL,
    oof_shard character varying(100) COLLATE pg_catalog."default",
    CONSTRAINT orders_pkey PRIMARY KEY (id),
    CONSTRAINT orders_unique_order_uid UNIQUE (order_uid)
);

CREATE TABLE IF NOT EXISTS orders.payments
(
    id uuid NOT NULL DEFAULT gen_random_uuid(),
    transaction character varying(250) COLLATE pg_catalog."default" NOT NULL,
    request_id character varying(250) COLLATE pg_catalog."default",
    currency character varying(10) COLLATE pg_catalog."default" NOT NULL,
    provider character varying(100) COLLATE pg_catalog."default" NOT NULL,
    amount numeric(10, 2) NOT NULL,
    payment_dt integer NOT NULL,
    bank character varying(20) COLLATE pg_catalog."default" NOT NULL,
    delivery_cost numeric(10, 2) NOT NULL,
    goods_total numeric(10, 2) NOT NULL,
    custom_fee integer NOT NULL,
    order_id uuid NOT NULL,
    CONSTRAINT payments_pkey PRIMARY KEY (id)
);

ALTER TABLE IF EXISTS orders.deliveries
    ADD CONSTRAINT fk_deliveries_order_id FOREIGN KEY (order_id)
        REFERENCES orders.orders (id) MATCH SIMPLE
        ON UPDATE NO ACTION
        ON DELETE CASCADE
        NOT VALID;


ALTER TABLE IF EXISTS orders.order_items
    ADD CONSTRAINT fk_order_items_order_id FOREIGN KEY (order_id)
        REFERENCES orders.orders (id) MATCH SIMPLE
        ON UPDATE NO ACTION
        ON DELETE CASCADE
        NOT VALID;


ALTER TABLE IF EXISTS orders.payments
    ADD CONSTRAINT fk_payments_order_id FOREIGN KEY (order_id)
        REFERENCES orders.orders (id) MATCH SIMPLE
        ON UPDATE NO ACTION
        ON DELETE CASCADE
        NOT VALID;
