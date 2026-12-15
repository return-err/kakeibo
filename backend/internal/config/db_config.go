package config

import (
	"fmt"
	"os"
	"strings"
)

type DBConfig struct {
	Host     string
	Port     string
	User     string
	Password string
	Name     string
}

func LoadDBConfig() (*DBConfig, error) {
	require := []string{
		"DB_USER",
		"DB_PASSWORD",
		"DB_NAME",
	}
	for _, key := range require {
		if strings.TrimSpace(os.Getenv(key)) == "" {
			return nil, fmt.Errorf("%s is required", key)
		}
	}

	return &DBConfig{
		Host:     "db",
		Port:     "5432",
		User:     os.Getenv("DB_USER"),
		Password: os.Getenv("DB_PASSWORD"),
		Name:     os.Getenv("DB_NAME"),
	}, nil
}
