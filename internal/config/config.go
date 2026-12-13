// Package config 读取启动配置。
//
// 小项目用环境变量就够了，不必先上配置文件。
// 没设置时使用默认值，这样 clone 下来可以直接 go run。
package config

import "os"

// Config 是进程活着期间不会变的设置。
type Config struct {
	// Addr 是监听地址，例如 :8080。
	Addr string
	// DBPath 是 SQLite 文件路径。
	DBPath string
	// Seed 为 true 时，空数据库会写入几笔示例账。
	Seed bool
}

// Load 从环境变量读取配置。
func Load() Config {
	return Config{
		Addr:   ":" + getenv("PORT", "8080"),
		DBPath: getenv("DB_PATH", "data/ledger.db"),
		Seed:   getenv("SEED", "1") != "0",
	}
}

func getenv(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}
