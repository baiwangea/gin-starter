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
// 环境变量是启动程序时附带的名字和值，例如 PORT=8081 go run ./cmd/server。
// 没设置就用第二个参数里的默认值，所以不配任何东西也能直接跑。
func Load() Config {
	return Config{
		Addr:   ":" + getenv("PORT", "8080"),
		DBPath: getenv("DB_PATH", "data/ledger.db"),
		Seed:   getenv("SEED", "1") != "0",
	}
}

// getenv 读取名为 key 的环境变量。没有设置或是空字符串时，用 fallback。
// os.Getenv 是 Go 标准库读环境变量的函数。
func getenv(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}
