package config

import (
	"github.com/NeF2le/wb_tech_orders/common/kafka"
	"github.com/NeF2le/wb_tech_orders/common/postgres"
	"github.com/ilyakaznacheev/cleanenv"
)

type OrdersConsumerConfig struct {
	KafkaTopic string `yaml:"kafka_topic" env:"KAFKA_TOPIC" env-required:"true"`
	KafkaGroup string `yaml:"kafka_group" env:"KAFKA_GROUP" env-required:"true"`
}

type Config struct {
	OrdersService OrdersConsumerConfig `yaml:"orders_consumer" env-prefix:"ORDERS_CONSUMER_"`
	Postgres      postgres.Config      `yaml:"postgres" env-prefix:"POSTGRES_"`
	KafkaConsumer kafka.ReaderConfig   `yaml:"kafka" env-prefix:"KAFKA_CONSUMER_"`

	LogLevel string `yaml:"log_level" env:"LOG_LEVEL" env-default:"debug"`
}

func New() (*Config, error) {
	var config Config
	if err := cleanenv.ReadConfig("../.env", &config); err != nil {
		return nil, err
	}
	return &config, nil
}
