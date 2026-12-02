package config

import (
	"os"
	"strconv"

	"gopkg.in/yaml.v3"
)

type Config struct {
	Env      string         `yaml:"env"`
	Server   ServerConfig   `yaml:"server"`
	Database DatabaseConfig `yaml:"database"`
}

type ServerConfig struct {
	Host    string `yaml:"host"`
	Port    string `yaml:"port"`
	Timeout int    `yaml:"timeout"`
}

type DatabaseConfig struct {
	Host     string `yaml:"host"`
	User     string `yaml:"user"`
	Password string `yaml:"password"`
	Name     string `yaml:"name"`
	Port     string `yaml:"port"`
	Sslmode  string `yaml:"sslmode"`
}

func ConfigInit(path string) (Config, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return Config{}, err
	}

	cfg := Config{
		Env: "local",
		Server: ServerConfig{
			Host:    "0.0.0.0",
			Port:    ":8080",
			Timeout: 10,
		},
		Database: DatabaseConfig{
			Host:    "localhost",
			Port:    "5432",
			Sslmode: "disable",
		},
	}
	if err := yaml.Unmarshal(data, &cfg); err != nil {
		return Config{}, err
	}

	applyEnvOverrides(&cfg)

	return cfg, nil
}

func applyEnvOverrides(cfg *Config) {
	applyStringEnv("APP_ENV", &cfg.Env)
	applyStringEnv("SERVER_HOST", &cfg.Server.Host)
	applyStringEnv("SERVER_PORT", &cfg.Server.Port)
	if value := os.Getenv("SERVER_TIMEOUT"); value != "" {
		if timeout, err := strconv.Atoi(value); err == nil {
			cfg.Server.Timeout = timeout
		}
	}

	applyStringEnv("DB_HOST", &cfg.Database.Host)
	applyStringEnv("DB_USER", &cfg.Database.User)
	applyStringEnv("DB_NAME", &cfg.Database.Name)
	applyStringEnv("DB_PORT", &cfg.Database.Port)
	applyStringEnv("DB_SSLMODE", &cfg.Database.Sslmode)

	if password := os.Getenv("DB_PASSWORD"); password != "" {
		cfg.Database.Password = password
	} else {
		applyStringEnv("POSTGRES_PASSWORD", &cfg.Database.Password)
	}
}

func applyStringEnv(name string, destination *string) {
	if value := os.Getenv(name); value != "" {
		*destination = value
	}
}
