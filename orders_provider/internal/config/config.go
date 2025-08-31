package config

import (
	"github.com/NeF2le/wb_tech_orders/common/kafka"
	"github.com/ilyakaznacheev/cleanenv"
)

type OrdersProviderConfig struct {
	KafkaTopic string `yaml:"kafka_topic" env:"KAFKA_TOPIC" env-required:"true"`
	KafkaGroup string `yaml:"kafka_group" env:"KAFKA_GROUP" env-required:"true"`
}

type Config struct {
	OrdersService OrdersProviderConfig `yaml:"orders_provider" env-prefix:"ORDERS_PROVIDER_"`
	KafkaProvider kafka.WriterConfig   `yaml:"kafka" env-prefix:"KAFKA_PROVIDER_"`

	LogLevel string `yaml:"log_level" env:"LOG_LEVEL" env-default:"debug"`
}

func New() (*Config, error) {
	var config Config
	if err := cleanenv.ReadConfig("../.env", &config); err != nil {
		return nil, err
	}
	return &config, nil
}
