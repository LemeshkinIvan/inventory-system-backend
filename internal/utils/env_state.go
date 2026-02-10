package utils

import (
	"os"
	"strconv"
	"time"

	"github.com/joho/godotenv"
)

func LoadConfig() error {
	envPath := os.Getenv("APP_ENV_PATH")
	err := godotenv.Load(envPath)
	if err != nil {
		return err
	}

	return nil
}

func GetString(key string) string {
	return os.Getenv(key)
}

func GetTimeDuration(key string) time.Duration {
	data, err := time.ParseDuration(os.Getenv(key))
	if err != nil {
		return time.Duration(time.Duration.Milliseconds(10))
	}
	return data
}

func GetInt(key string) int {
	num, err := strconv.Atoi(os.Getenv(key))
	if err != nil {
		return 0
	}
	return num
}

func GetInt64(key string) int64 {
	num, err := strconv.ParseInt(os.Getenv(key), 10, 64)
	if err != nil {
		return 0
	}

	return num
}
