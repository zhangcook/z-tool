package config

import (
	"testing"
)

func TestInitConfig(t *testing.T) {
	// 测试配置初始化
	cfg, err := InitConfig("./config.yaml")
	if err != nil {
		t.Fatalf("初始化配置失败: %v", err)
	}

	// 验证 Nacos 配置
	if cfg.Nacos.ServerAddr == "" {
		t.Error("Nacos ServerAddr 为空")
	}

	// 验证 MySQL 配置
	if cfg.App.MySQL.Host == "" {
		t.Error("MySQL Host 为空")
	}

	// 验证 Redis 配置
	if cfg.App.Redis.Host == "" {
		t.Error("Redis Host 为空")
	}

	// 打印配置信息
	cfg.PrintConfig()
}

func TestGetMySQLDSN(t *testing.T) {
	cfg, err := InitConfig("./config.yaml")
	if err != nil {
		t.Fatalf("初始化配置失败: %v", err)
	}

	dsn := cfg.GetMySQLDSN()
	if dsn == "" {
		t.Error("MySQL DSN 为空")
	}
	t.Logf("MySQL DSN: %s", dsn)
}

func TestGetRedisAddr(t *testing.T) {
	cfg, err := InitConfig("./config.yaml")
	if err != nil {
		t.Fatalf("初始化配置失败: %v", err)
	}

	addr := cfg.GetRedisAddr()
	if addr == "" {
		t.Error("Redis Addr 为空")
	}
	t.Logf("Redis Addr: %s", addr)
}
