package config

import (
	"log"
	"os"
	"strconv"

	"github.com/joho/godotenv"
)

type Config struct {
	ModelApiKey string
	Port        int
	ModelName   string
	OllamaModel string
}

func Load() *Config {
	// Загружаем .env (ошибку игнорируем, если файла нет — например, в проде)
	if err := godotenv.Load(); err != nil {
		log.Println("no .env file found, using environment variables")
	}
	ollamaModel := os.Getenv("OLLAMA_MODEL")

	apiKey := os.Getenv("DEEPSEEK_API_KEY")
	if apiKey == "" && ollamaModel == "" {
		log.Fatal("DEEPSEEK_API_KEY is not set (or set OLLAMA_MODEL for local model)")
	}

	// Порт: парсим строку в int, при ошибке — дефолт 8080
	port := 8080
	if p := os.Getenv("PORT"); p != "" {
		parsed, err := strconv.Atoi(p)
		if err != nil {
			log.Fatalf("invalid PORT value %q: %v", p, err)
		}
		port = parsed
	}

	// Имя модели: дефолт, если не задано
	modelName := os.Getenv("MODEL_NAME")
	if modelName == "" {
		modelName = "deepseek-chat"
	}

	return &Config{
		ModelApiKey: apiKey,
		Port:        port,
		ModelName:   modelName,
		OllamaModel: ollamaModel,
	}
}
