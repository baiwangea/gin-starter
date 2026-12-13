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
