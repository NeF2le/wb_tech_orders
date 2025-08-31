package config

import (
	"github.com/ilyakaznacheev/cleanenv"
	"time"
)

type OrdersServiceConfig struct {
	Host      string        `yaml:"host" env:"HOST"`
	Port      string        `yaml:"port" env:"PORT"`
	Timeout   time.Duration `yaml:"timeout" env:"TIMEOUT" env-default:"10s"`
	Retries   uint8         `yaml:"retries" env:"RETRIES" env-default:"3"`
	BaseDelay time.Duration `yaml:"base_delay" env:"BASE_DELAY" env-default:"1s"`
}

type GatewayConfig struct {
	UnknownRefererValue string        `yaml:"unknown_referer_value" env:"UNKNOWN_REFERER_VALUE" env-default:"unknown"`
	ShutdownTimeout     time.Duration `yaml:"shutdown_timeout" env:"SHUTDOWN_TIMEOUT" env-default:"10s"`
}

type Config struct {
	OrdersService OrdersServiceConfig `yaml:"orders_service" env-prefix:"ORDERS_SERVICE_"`
	Gateway       GatewayConfig       `yaml:"gateway" env-prefix:"GATEWAY_"`
	HTTPPort      int                 `yaml:"http_port" env:"HTTP_PORT" env-default:"8081"`
}

func New() (*Config, error) {
	var cfg Config
	if err := cleanenv.ReadConfig("../.env", &cfg); err != nil {
		return nil, err
	}
	return &cfg, nil
}
