// Package config 读取启动配置。
//
// 启动时先读项目根目录的 .env，没有写到的项再用这里的默认值。
// 这样 clone 下来可以直接 go run。
package config

import (
	"bufio"
	"log"
	"os"
	"strings"
)

// Config 是进程活着期间不会变的设置。
type Config struct {
	// Addr 是监听地址，例如 :8080。
	Addr string
	// DBPath 是 SQLite 文件路径。
	DBPath string
	// Seed 为 true 时，空数据库会写入几笔示例账。
	Seed bool
	// TelegramToken 是 BotFather 给的令牌。空字符串表示不启动机器人。
	TelegramToken string
	// TelegramChatID 只允许这一个聊天使用机器人。空字符串表示不限制。
	TelegramChatID string
}

// LoadDotEnv 读取项目根目录的 .env，把里面的 KEY=VALUE 放进进程的环境变量。
// 文件不存在不算错误，这时仍然使用 Load 里的默认值。
// .env 里写了的项会盖过终端里已经 export 的同名变量。
// 否则像 ~/.bash_profile 里残留的 TELEGRAM_BOT_TOKEN 会一直盖住 .env，机器人就连错账号。
// 改完 .env 要重新 go run，正在跑的进程不会自己重新读文件。
func LoadDotEnv() error {
	f, err := os.Open(".env")
	if err != nil {
		if os.IsNotExist(err) {
			return nil
		}
		return err
	}
	defer f.Close()

	scanner := bufio.NewScanner(f)
	for scanner.Scan() {
		key, value, ok := parseEnvLine(scanner.Text())
		if !ok {
			continue
		}
		// 只提示名字，不把令牌打进日志。
		if old := os.Getenv(key); old != "" && old != value {
			log.Printf("使用 .env 中的 %s，不再用终端里原来的值", key)
		}
		if err := os.Setenv(key, value); err != nil {
			return err
		}
	}
	return scanner.Err()
}

// parseEnvLine 解析一行。空行和 # 开头的注释返回 ok=false。
// 支持 PORT=8080，也支持两侧的空格和值上的引号。
func parseEnvLine(line string) (key, value string, ok bool) {
	line = strings.TrimSpace(line)
	if line == "" || strings.HasPrefix(line, "#") {
		return "", "", false
	}
	key, value, found := strings.Cut(line, "=")
	if !found {
		return "", "", false
	}
	key = strings.TrimSpace(key)
	value = strings.TrimSpace(value)
	value = strings.Trim(value, `"'`)
	if key == "" {
		return "", "", false
	}
	return key, value, true
}

// Load 从环境变量读取配置。
// 请先调用 LoadDotEnv，这样 .env 里的值才会被 os.Getenv 看到。
// 环境变量和 .env 都没写时，用 getenv 的第二个参数，所以不配任何东西也能直接跑。
func Load() Config {
	return Config{
		Addr:           ":" + getenv("PORT", "8080"),
		DBPath:         getenv("DB_PATH", "data/ledger.db"),
		Seed:           getenv("SEED", "1") != "0",
		TelegramToken:  getenv("TELEGRAM_BOT_TOKEN", ""),
		TelegramChatID: getenv("TELEGRAM_CHAT_ID", ""),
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
