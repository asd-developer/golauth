package config

import (
	"os"
)

type PostgresConfig struct {
	Host     string
	Port     string
	DbName   string
	Password string
}

func recoverPanic() {
	if r := recover(); r != nil {
	}
}

func getRequiredEnv(key string) string {
	value := os.Getenv(key)
	if value == "" {
		panic("Missing required environment variable: " + key)
	}
	return value
}

func LoadConfig() PostgresConfig {
	postgresCfg := PostgresConfig{
		Host:     getRequiredEnv("POSTGRES_HOST"),
		Port:     getRequiredEnv("POSTGRES_PORT"),
		DbName:   getRequiredEnv("POSTGRES_DB"),
		Password: getRequiredEnv("POSTGRES_PASSWORD"),
	}
	return postgresCfg
}
