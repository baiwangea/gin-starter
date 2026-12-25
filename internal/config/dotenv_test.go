package config

import "testing"

func TestParseEnvLine(t *testing.T) {
	key, value, ok := parseEnvLine("  PORT = 8081  ")
	if !ok || key != "PORT" || value != "8081" {
		t.Fatalf("解析普通行失败：%q %q %v", key, value, ok)
	}

	key, value, ok = parseEnvLine(`DB_PATH="data/my.db"`)
	if !ok || key != "DB_PATH" || value != "data/my.db" {
		t.Fatalf("引号应该被去掉：%q %q", key, value)
	}

	if _, _, ok = parseEnvLine("# 这是注释"); ok {
		t.Fatal("注释行不应该被当成配置")
	}
	if _, _, ok = parseEnvLine("   "); ok {
		t.Fatal("空行不应该被当成配置")
	}
}

func TestLoadDefaults(t *testing.T) {
	for _, key := range []string{
		"APP_ENV", "HTTP_HOST", "PORT", "PUBLIC_URL", "DB_PATH", "SEED", "GIN_MODE",
		"ACCESS_LOG", "HTTP_READ_HEADER_TIMEOUT", "HTTP_SHUTDOWN_TIMEOUT",
		"TRUSTED_PROXIES", "TELEGRAM_POLL_TIMEOUT",
	} {
		t.Setenv(key, "")
	}

	t.Setenv("APP_ENV", "local")
	cfg, err := Load()
	if err != nil {
		t.Fatal(err)
	}
	if cfg.Addr != ":8080" || !cfg.Seed || cfg.GinMode != "debug" || !cfg.AccessLog || cfg.TelegramPollTimeout != 30 {
		t.Fatalf("本地默认值不对：%+v", cfg)
	}

	t.Setenv("APP_ENV", "线上")
	cfg, err = Load()
	if err != nil {
		t.Fatal(err)
	}
	if cfg.AppEnv != "production" || cfg.Addr != "127.0.0.1:8080" || cfg.Seed || cfg.GinMode != "release" {
		t.Fatalf("线上默认值不对：%+v", cfg)
	}

	t.Setenv("SEED", "1")
	t.Setenv("HTTP_HOST", "0.0.0.0")
	cfg, err = Load()
	if err != nil {
		t.Fatal(err)
	}
	if !cfg.Seed || cfg.HTTPHost != "0.0.0.0" {
		t.Fatalf("写明的配置应该盖过线上默认值：%+v", cfg)
	}
	if len(ProductionHints(cfg)) == 0 {
		t.Fatal("线上仍灌示例账、并监听所有网卡时应该给出提醒")
	}
}

func TestLoadRejectsBadValues(t *testing.T) {
	t.Setenv("APP_ENV", "local")
	t.Setenv("PORT", "abc")
	if _, err := Load(); err == nil {
		t.Fatal("非法端口应该失败")
	}
	t.Setenv("PORT", "8080")
	t.Setenv("TRUSTED_PROXIES", "not-an-ip")
	if _, err := Load(); err == nil {
		t.Fatal("非法代理地址应该失败")
	}
}

func TestNormalizeAppEnv(t *testing.T) {
	env, err := NormalizeAppEnv("线上")
	if err != nil || env != "production" {
		t.Fatalf("线上应识别为 production：%q %v", env, err)
	}
	env, err = NormalizeAppEnv("test")
	if err != nil || env != "test" {
		t.Fatalf("test 应保持为 test：%q %v", env, err)
	}
	if _, err := NormalizeAppEnv("staging"); err == nil {
		t.Fatal("不认识的环境应该失败")
	}
}
