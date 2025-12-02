package config

import (
	"os"

	"wheres-my-pizza/internal/shared/broker"
	"wheres-my-pizza/internal/shared/postgres"
)

type Config struct {
	DB           *postgres.DBConfig
	BrokerConfig *broker.BrokerConfig
}

func LoadConfig() *Config {
	postgresHost := getEnv("POSTGRES_HOST", "localhost")
	postgresPort := getEnv("POSTGRES_PORT", "5432")
	postgresUser := getEnv("POSTGRES_USER", "postgres")
	postgresPassword := getEnv("POSTGRES_PASSWORD", "postgres")
	postgresDBName := getEnv("POSTGRES_DB", "postgres")

	rabbitHost := getEnv("RABBIT_HOST", "localhost")
	rabbitPort := getEnv("RABBIT_PORT", "5672")
	rabbitVHost := getEnv("RABBIT_VHOST", "/")
	rabbitUser := getEnv("RABBIT_USER", "guest")
	rabbitPassword := getEnv("RABBIT_PASSWORD", "guest")

	return &Config{
		DB: &postgres.DBConfig{
			Host:     postgresHost,
			Port:     postgresPort,
			User:     postgresUser,
			Password: postgresPassword,
			DBName:   postgresDBName,
		},
		BrokerConfig: &broker.BrokerConfig{
			Host:     rabbitHost,
			Port:     rabbitPort,
			VHost:    rabbitVHost,
			User:     rabbitUser,
			Password: rabbitPassword,
		},
	}
}

func getEnv(key, defaultValue string) string {
	if value, exists := os.LookupEnv(key); exists {
		return value
	}
	return defaultValue
}
