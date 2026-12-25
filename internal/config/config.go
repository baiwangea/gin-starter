// Package config 读取启动配置。
//
// 启动时先读项目根目录的 .env，没有写到的项再用这里的默认值。
// 这样 clone 下来可以直接 go run。
package config

import (
	"bufio"
	"fmt"
	"log"
	"net"
	"os"
	"strconv"
	"strings"
	"time"
)

// Config 是进程活着期间不会变的设置。
type Config struct {
	// AppEnv 是当前环境：local 本地、test 测试、production 线上。
	AppEnv string
	// HTTPHost 是监听的网卡。空字符串表示所有网卡。
	HTTPHost string
	// Port 是监听端口，例如 8080。
	Port string
	// Addr 是交给 http.Server 的地址，由 HTTPHost 和 Port 拼出来。
	Addr string
	// PublicURL 是启动日志里给浏览器打开的地址。空则按监听地址拼。
	PublicURL string
	// DBPath 是 SQLite 文件路径。
	DBPath string
	// Seed 为 true 时，空数据库会写入几笔示例账。
	Seed bool
	// GinMode 是 debug、release 或 test。release 不打印路由表。
	GinMode string
	// AccessLog 为 false 时不记录每一条访问日志。
	AccessLog bool
	// ReadHeaderTimeout 限制客户端多久没把请求头发完。
	ReadHeaderTimeout time.Duration
	// ShutdownTimeout 是 Ctrl+C 之后最多再等多久。
	ShutdownTimeout time.Duration
	// TrustedProxies 是前面的 Nginx 或 Caddy 地址。空表示不信任代理头。
	TrustedProxies []string
	// TelegramToken 是 BotFather 给的令牌。空字符串表示不启动机器人。
	TelegramToken string
	// TelegramChatID 只允许这一个聊天使用机器人。空字符串表示不限制。
	TelegramChatID string
	// TelegramPollTimeout 是长轮询一次最多等多少秒。
	TelegramPollTimeout int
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
// APP_ENV 写错时返回错误，避免带着一个不认识的环境把服务跑起来。
func Load() (Config, error) {
	appEnv, err := NormalizeAppEnv(getenv("APP_ENV", "local"))
	if err != nil {
		return Config{}, err
	}
	// 线上没单独写的项，用更稳妥的默认值：不灌示例账、关掉路由表、只听本机。
	// 文件里写了的值仍然优先，所以本地把 APP_ENV 改成线上时，不会悄悄改掉你写明的端口。
	base := localDefaults()
	if appEnv == "production" {
		base = productionDefaults()
	}

	port, err := portString(getenv("PORT", base.port))
	if err != nil {
		return Config{}, err
	}
	host := strings.TrimSpace(getenv("HTTP_HOST", base.host))
	ginMode, err := normalizeGinMode(getenv("GIN_MODE", base.ginMode))
	if err != nil {
		return Config{}, err
	}
	readHeader, err := seconds("HTTP_READ_HEADER_TIMEOUT", getenv("HTTP_READ_HEADER_TIMEOUT", "5"))
	if err != nil {
		return Config{}, err
	}
	shutdown, err := seconds("HTTP_SHUTDOWN_TIMEOUT", getenv("HTTP_SHUTDOWN_TIMEOUT", "5"))
	if err != nil {
		return Config{}, err
	}
	poll, err := boundedInt("TELEGRAM_POLL_TIMEOUT", getenv("TELEGRAM_POLL_TIMEOUT", "30"), 1, 50)
	if err != nil {
		return Config{}, err
	}
	proxies, err := parseProxies(os.Getenv("TRUSTED_PROXIES"))
	if err != nil {
		return Config{}, err
	}
	accessLog, err := parseBool("ACCESS_LOG", getenv("ACCESS_LOG", "1"))
	if err != nil {
		return Config{}, err
	}

	return Config{
		AppEnv:              appEnv,
		HTTPHost:            host,
		Port:                port,
		Addr:                joinHostPort(host, port),
		PublicURL:           strings.TrimSpace(os.Getenv("PUBLIC_URL")),
		DBPath:              getenv("DB_PATH", base.dbPath),
		Seed:                getenv("SEED", base.seed) != "0",
		GinMode:             ginMode,
		AccessLog:           accessLog,
		ReadHeaderTimeout:   readHeader,
		ShutdownTimeout:     shutdown,
		TrustedProxies:      proxies,
		TelegramToken:       os.Getenv("TELEGRAM_BOT_TOKEN"),
		TelegramChatID:      strings.TrimSpace(os.Getenv("TELEGRAM_CHAT_ID")),
		TelegramPollTimeout: poll,
	}, nil
}

// envDefaults 是某个环境在「这项没写」时使用的值。
type envDefaults struct {
	host    string
	port    string
	dbPath  string
	seed    string
	ginMode string
}

func localDefaults() envDefaults {
	return envDefaults{port: "8080", dbPath: "data/ledger.db", seed: "1", ginMode: "debug"}
}

func productionDefaults() envDefaults {
	return envDefaults{host: "127.0.0.1", port: "8080", dbPath: "data/ledger.db", seed: "0", ginMode: "release"}
}

// ProductionHints 在线上配置看起来还像本地时，给出可以打到日志里的提醒。
// 不阻止启动：你明确写了 SEED=1，就按你写的来。
func ProductionHints(cfg Config) []string {
	if cfg.AppEnv != "production" {
		return nil
	}
	var hints []string
	if cfg.Seed {
		hints = append(hints, "线上环境仍会写入示例账。空库上线请把 SEED 改成 0")
	}
	if cfg.GinMode != "release" {
		hints = append(hints, "线上环境仍会打印路由表。请把 GIN_MODE 改成 release")
	}
	if cfg.HTTPHost == "" || cfg.HTTPHost == "0.0.0.0" {
		hints = append(hints, "线上正在监听所有网卡。前面没有反向代理时，别人能直接访问记账接口")
	}
	return hints
}

// NormalizeAppEnv 把 .env 里的 APP_ENV 收成三个固定值：local、test、production。
// 中文「本地 / 测试 / 线上」和英文都可以写，程序内部只用英文，避免后面到处比较两种写法。
func NormalizeAppEnv(raw string) (string, error) {
	switch strings.TrimSpace(raw) {
	case "local", "本地":
		return "local", nil
	case "test", "测试":
		return "test", nil
	case "production", "prod", "线上", "生产":
		return "production", nil
	default:
		return "", fmt.Errorf("APP_ENV 只能是 local、test、production，也可以写 本地、测试、线上，现在是 %q", raw)
	}
}

// AppEnvLabel 把内部的英文环境名变成启动日志里给人看的中文。
func AppEnvLabel(appEnv string) string {
	switch appEnv {
	case "test":
		return "测试"
	case "production":
		return "线上"
	default:
		return "本地"
	}
}

// getenv 读取名为 key 的环境变量。没有设置或是空字符串时，用 fallback。
// os.Getenv 是 Go 标准库读环境变量的函数。
func getenv(key, fallback string) string {
	if v := strings.TrimSpace(os.Getenv(key)); v != "" {
		return v
	}
	return fallback
}

func joinHostPort(host, port string) string {
	if host == "" {
		return ":" + port
	}
	return net.JoinHostPort(host, port)
}

func portString(raw string) (string, error) {
	n, err := strconv.Atoi(raw)
	if err != nil || n < 1 || n > 65535 {
		return "", fmt.Errorf("PORT 必须是 1 到 65535 的整数，现在是 %q", raw)
	}
	return strconv.Itoa(n), nil
}

func normalizeGinMode(raw string) (string, error) {
	switch strings.ToLower(strings.TrimSpace(raw)) {
	case "debug":
		return "debug", nil
	case "release":
		return "release", nil
	case "test":
		return "test", nil
	default:
		return "", fmt.Errorf("GIN_MODE 只能是 debug、release 或 test，现在是 %q", raw)
	}
}

func seconds(name, raw string) (time.Duration, error) {
	n, err := boundedInt(name, raw, 1, 120)
	if err != nil {
		return 0, err
	}
	return time.Duration(n) * time.Second, nil
}

func boundedInt(name, raw string, min, max int) (int, error) {
	n, err := strconv.Atoi(strings.TrimSpace(raw))
	if err != nil || n < min || n > max {
		return 0, fmt.Errorf("%s 必须是 %d 到 %d 的整数，现在是 %q", name, min, max, raw)
	}
	return n, nil
}

func parseBool(name, raw string) (bool, error) {
	switch strings.ToLower(strings.TrimSpace(raw)) {
	case "1", "true", "yes", "on":
		return true, nil
	case "0", "false", "no", "off":
		return false, nil
	default:
		return false, fmt.Errorf("%s 只能是 1 或 0，现在是 %q", name, raw)
	}
}

func parseProxies(raw string) ([]string, error) {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return nil, nil
	}
	var out []string
	for _, part := range strings.Split(raw, ",") {
		part = strings.TrimSpace(part)
		if part == "" {
			continue
		}
		if net.ParseIP(part) == nil {
			if _, _, err := net.ParseCIDR(part); err != nil {
				return nil, fmt.Errorf("TRUSTED_PROXIES 里的 %q 不是 IP 或网段，例如 127.0.0.1", part)
			}
		}
		out = append(out, part)
	}
	return out, nil
}
