package database

import (
	"context"
	"fmt"
	"log"
	"time"

	"github.com/go-redis/redis/v8"
	"gorm.io/driver/mysql"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
	"z-TOOL/config"
)

var (
	DB          *gorm.DB
	RedisClient *redis.Client
)

// InitDatabase 初始化数据库连接
func InitDatabase(cfg *config.Config) error {
	// 初始化 MySQL
	if err := initMySQL(cfg); err != nil {
		return fmt.Errorf("初始化 MySQL 失败: %w", err)
	}

	// 初始化 Redis
	if err := initRedis(cfg); err != nil {
		return fmt.Errorf("初始化 Redis 失败: %w", err)
	}

	log.Println("✅ 数据库连接初始化成功")
	return nil
}

// initMySQL 初始化 MySQL 连接
func initMySQL(cfg *config.Config) error {
	dsn := cfg.GetMySQLDSN()
	log.Printf("🔄 正在连接 MySQL: %s:%d/%s", 
		cfg.App.MySQL.Host, 
		cfg.App.MySQL.Port, 
		cfg.App.MySQL.Data)

	var err error
	DB, err = gorm.Open(mysql.Open(dsn), &gorm.Config{
		Logger: logger.Default.LogMode(logger.Info),
		NowFunc: func() time.Time {
			return time.Now().Local()
		},
	})

	if err != nil {
		log.Printf("❌ MySQL 连接失败: %v", err)
		return fmt.Errorf("连接 MySQL 失败: %w", err)
	}

	// 获取底层 SQL DB 并配置连接池
	sqlDB, err := DB.DB()
	if err != nil {
		return fmt.Errorf("获取 SQL DB 失败: %w", err)
	}

	// 设置连接池参数
	sqlDB.SetMaxIdleConns(10)           // 最大空闲连接数
	sqlDB.SetMaxOpenConns(100)          // 最大打开连接数
	sqlDB.SetConnMaxLifetime(time.Hour) // 连接最大生命周期

	// 测试连接
	if err := sqlDB.Ping(); err != nil {
		return fmt.Errorf("MySQL 连接测试失败: %w", err)
	}

	log.Println("✅ MySQL 连接成功")
	return nil
}

// initRedis 初始化 Redis 连接
func initRedis(cfg *config.Config) error {
	redisAddr := cfg.GetRedisAddr()
	log.Printf("🔄 正在连接 Redis: %s", redisAddr)
	
	RedisClient = redis.NewClient(&redis.Options{
		Addr:         redisAddr,
		Password:     cfg.GetRedisPassword(),
		DB:           0, // 默认 DB 0
		PoolSize:     10,
		MinIdleConns: 5,
		MaxRetries:   3,
		DialTimeout:  5 * time.Second,
		ReadTimeout:  3 * time.Second,
		WriteTimeout: 3 * time.Second,
	})

	// 测试连接
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if err := RedisClient.Ping(ctx).Err(); err != nil {
		log.Printf("❌ Redis 连接失败: %v", err)
		return fmt.Errorf("Redis 连接测试失败: %w", err)
	}

	log.Println("✅ Redis 连接成功")
	return nil
}

// Close 关闭数据库连接
func Close() error {
	// 关闭 MySQL
	if DB != nil {
		sqlDB, err := DB.DB()
		if err != nil {
			return err
		}
		if err := sqlDB.Close(); err != nil {
			return err
		}
	}

	// 关闭 Redis
	if RedisClient != nil {
		if err := RedisClient.Close(); err != nil {
			return err
		}
	}

	log.Println("✅ 数据库连接已关闭")
	return nil
}



