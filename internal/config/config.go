package config

import (
	"log"

	"github.com/ilyakaznacheev/cleanenv"
)

type Config struct {
	App struct {
		Port string `yaml:"port" env-default:"8080"`
	} `yaml:"app"`
	DB struct {
		Host     string `yaml:"host" env-required:"true"`
		Port     string `yaml:"port" env-required:"true"`
		Name     string `yaml:"name" env-required:"true"`
		User     string `env:"DB_USER" env-required:"true"`
		Password string `env:"DB_PASSWORD" env-required:"true"`
		SSLMode  string `yaml:"ssl_mode" env-default:"disable"`
	} `yaml:"database"`
}

func MustLoad() *Config {
	var cfg Config

	// Читаем файл config.yaml. 
	// Если его нет или в нем ошибки — программа завершится с логом.
	if err := cleanenv.ReadConfig("config.yaml", &cfg); err != nil {
		log.Fatalf("Ошибка чтения конфигурации: %s", err)
	}

	return &cfg
}
