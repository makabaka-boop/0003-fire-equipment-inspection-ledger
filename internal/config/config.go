package config

import (
	"os"
)

// Config 服务运行配置，来自环境变量并提供合理默认值。
type Config struct {
	Addr      string
	DBPath    string
	StaticDir string
}

// Load 从环境变量读取配置，端口固定 8080。
func Load() Config {
	return Config{
		Addr:      getEnv("ADDR", ":8080"),
		DBPath:    getEnv("DB_PATH", "fire-ledger.db"),
		StaticDir: getEnv("STATIC_DIR", "web"),
	}
}

func getEnv(key, def string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return def
}
