package config

import (
	"log"
	"os"

	"github.com/joho/godotenv"
)

type Config struct {
	ModelApiKey string
}

func Load() *Config {
	// Загружаем .env (ошибку игнорируем, если файла нет — например, в проде)
	if err := godotenv.Load(); err != nil {
		log.Println("no .env file found, using environment variables")
	}

	apiKey := os.Getenv("DEEPSEEK_API_KEY")
	if apiKey == "" {
		log.Fatal("DEEPSEEK_API_KEY is not set")
	}

	return &Config{
		ModelApiKey: apiKey,
	}
}