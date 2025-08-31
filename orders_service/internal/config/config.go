package config

import (
	"github.com/NeF2le/wb_tech_orders/common/kafka"
	"github.com/NeF2le/wb_tech_orders/common/postgres"
	"github.com/NeF2le/wb_tech_orders/common/redis"
	"github.com/ilyakaznacheev/cleanenv"
	"time"
)

type OrdersServiceConfig struct {
	Host            string        `yaml:"host" env:"HOST" env-default:"localhost"`
	Port            int64         `yaml:"port" env:"PORT" env-default:"7070"`
	ReadTimeout     time.Duration `yaml:"read_timeout" env:"READ_TIMEOUT" env-default:"5s"`
	WriteTimeout    time.Duration `yaml:"write_timeout" env:"WRITE_TIMEOUT" env-default:"5s"`
	ShutdownTimeout time.Duration `yaml:"shutdown_timeout" env:"SHUTDOWN_TIMEOUT" env-default:"5s"`

	RedisDB        int    `yaml:"redis_db" env:"REDIS_DB" env-required:"true"`
	MigrationsPath string `yaml:"migrations_path" env:"MIGRATIONS_PATH" env-required:"true"`
}

type Config struct {
	OrdersService OrdersServiceConfig `yaml:"orders_service" env-prefix:"ORDERS_SERVICE_"`
	Postgres      postgres.Config     `yaml:"postgres" env-prefix:"POSTGRES_"`
	Redis         redis.Config        `yaml:"redis" env-prefix:"REDIS_"`
	KafkaConsumer kafka.ReaderConfig  `yaml:"kafka" env-prefix:"KAFKA_CONSUMER_"`
	KafkaProvider kafka.WriterConfig  `yaml:"kafka" env-prefix:"KAFKA_PROVIDER_"`

	LogLevel string `yaml:"log_level" env:"LOG_LEVEL" env-default:"debug"`
}

func New() (*Config, error) {
	var config Config
	if err := cleanenv.ReadConfig("../.env", &config); err != nil {
		return nil, err
	}
	return &config, nil
}
