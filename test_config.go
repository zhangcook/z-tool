// +build ignore

package main

import (
	"log"
	"z-TOOL/config"
)

func main() {
	log.Println("🚀 开始测试 Nacos 配置中心连接...")

	// 初始化配置
	cfg, err := config.InitConfig("./config/config.yaml")
	if err != nil {
		log.Fatalf("❌ 初始化配置失败: %v", err)
	}

	// 打印配置信息
	cfg.PrintConfig()

	// 测试工具方法
	log.Printf("\n📌 MySQL DSN: %s", cfg.GetMySQLDSN())
	log.Printf("📌 Redis Addr: %s", cfg.GetRedisAddr())
	log.Printf("📌 Redis Pass: %s", cfg.GetRedisPassword())

	log.Println("\n✅ 配置测试完成！")
}




