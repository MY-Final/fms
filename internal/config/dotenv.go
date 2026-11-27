package config

import (
	"github.com/joho/godotenv"
)

// godotenvLoad 兼容本地开发：存在 .env 时加载，不存在时静默忽略。
func godotenvLoad() error {
	return godotenv.Load(".env")
}
