package config

import (
	"os"
	"strconv"

	"github.com/joho/godotenv"
)

func LoadConfig() (*Config, error) {
	err := godotenv.Load()
	if err != nil {
		return nil, err
	}

	cfg := &Config{}
	if os.Getenv("PORT") == "" {
		cfg.Port = 8080
	} else {
		port := os.Getenv("PORT")
		numberPort, err := strconv.Atoi(port)
		if err != nil {
			return nil, err
		}
		cfg.Port = numberPort
	}
	return cfg, nil
}
