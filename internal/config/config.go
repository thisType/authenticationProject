package config

import (
	"errors"
	"os"
	"strings"

	"github.com/joho/godotenv"
)

type Config struct {
	MongoDbName string
	MongoURI    string
	JwtSecret   string
}

func ReadEnv() (Config, error) {
	_ = godotenv.Load()
	cfg := Config{
		MongoDbName: strings.TrimSpace(os.Getenv("MONGO_DB_NAME")),
		JwtSecret:   strings.TrimSpace(os.Getenv("JWT_SECRET")),
		MongoURI:    strings.TrimSpace(os.Getenv("MONGO_URI")),
	}

	if cfg.MongoURI == "" {
		return Config{}, errors.New("env variable MONGO_URI missing")
	}
	if cfg.MongoDbName == "" {
		return Config{}, errors.New("env variable MONGO_DB_NAME missing")
	}
	if cfg.MongoURI == "" {
		return Config{}, errors.New("env variable MONGO_URI missing")
	}
	return cfg, nil

}
