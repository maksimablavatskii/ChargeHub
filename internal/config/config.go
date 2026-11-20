package config

import (
	"fmt"
	"os"
	"strconv"
)

type Config struct {
	HTTPPort int
	DB       DatabaseConfig
}

type DatabaseConfig struct {
	Host     string
	Port     int
	User     string
	Password string
	Name     string
}

func Load() (Config, error) {
	httpPort := os.Getenv("HTTP_PORT")

	if httpPort == "" {
		httpPort = "8080"
	}

	port, err := strconv.Atoi(httpPort)
	if err != nil {
		return Config{}, fmt.Errorf("invalid HTTPPort: %w", err)
	}

	if port <= 0 || port > 65535 {
		return Config{}, fmt.Errorf(
			"invalid HTTP_PORT %d: must be between 1 and 65535",
			port,
		)
	}

	host := os.Getenv("DB_HOST")
	if host == "" {
		return Config{}, fmt.Errorf("DB_HOST is required")
	}

	dbPort := os.Getenv("DB_PORT")

	if dbPort == "" {
		return Config{}, fmt.Errorf("DB_PORT is required")
	}

	portDB, err := strconv.Atoi(dbPort)
	if err != nil {
		return Config{}, fmt.Errorf("invalid DB_PORT: %w", err)
	}

	if portDB <= 0 || portDB > 65535 {
		return Config{}, fmt.Errorf(
			"invalid DB_PORT %d: must be between 1 and 65535",
			portDB,
		)
	}

	user := os.Getenv("DB_USER")
	if user == "" {
		return Config{}, fmt.Errorf("DB_USER is required")
	}

	password := os.Getenv("DB_PASSWORD")
	if password == "" {
		return Config{}, fmt.Errorf("DB_PASSWORD is required")
	}

	name := os.Getenv("DB_NAME")
	if name == "" {
		return Config{}, fmt.Errorf("DB_NAME is required")
	}

	dbConfig := DatabaseConfig{
		Host:     host,
		Port:     portDB,
		User:     user,
		Password: password,
		Name:     name,
	}

	config := Config{
		HTTPPort: port,
		DB:       dbConfig,
	}

	return config, nil
}
