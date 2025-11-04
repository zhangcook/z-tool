// +build ignore

package main

import (
	"log"
	"z-TOOL/config"
	"z-TOOL/database"
)

func main() {
	log.Println("🚀 开始测试数据库连接和迁移...")

	// 初始化配置
	cfg, err := config.InitConfig("./config/config.yaml")
	if err != nil {
		log.Fatalf("❌ 初始化配置失败: %v", err)
	}

	// 初始化数据库
	if err := database.InitDatabase(cfg); err != nil {
		log.Fatalf("❌ 初始化数据库失败: %v", err)
	}

	// 执行数据库迁移
	if err := database.AutoMigrate(); err != nil {
		log.Fatalf("❌ 数据库迁移失败: %v", err)
	}

	// 创建初始数据
	if err := database.CreateInitialData(); err != nil {
		log.Printf("⚠️  创建初始数据失败: %v", err)
	}

	// 关闭数据库连接
	if err := database.Close(); err != nil {
		log.Printf("⚠️  关闭数据库连接失败: %v", err)
	}

	log.Println("✅ 数据库测试完成！")
}




