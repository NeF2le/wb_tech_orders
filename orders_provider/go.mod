module github.com/NeF2le/wb_tech_orders/orders_provider

go 1.24.5

replace github.com/NeF2le/wb_tech_orders/common => ../common

require (
	github.com/NeF2le/wb_tech_orders/common v0.0.0-00010101000000-000000000000
	github.com/ilyakaznacheev/cleanenv v1.5.0
	github.com/segmentio/kafka-go v0.4.48
)

require (
	github.com/BurntSushi/toml v1.2.1 // indirect
	github.com/joho/godotenv v1.5.1 // indirect
	github.com/klauspost/compress v1.15.11 // indirect
	github.com/pierrec/lz4/v4 v4.1.16 // indirect
	gopkg.in/yaml.v3 v3.0.1 // indirect
	olympos.io/encoding/edn v0.0.0-20201019073823-d3554ca0b0a3 // indirect
)
