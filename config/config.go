package config

import (
	"encoding/json"
	"fmt"
	"log"

	"github.com/nacos-group/nacos-sdk-go/v2/clients"
	"github.com/nacos-group/nacos-sdk-go/v2/clients/config_client"
	"github.com/nacos-group/nacos-sdk-go/v2/common/constant"
	"github.com/nacos-group/nacos-sdk-go/v2/vo"
	"github.com/spf13/viper"
	"gopkg.in/yaml.v3"
)

// NacosConfig Nacos 连接配置
type NacosConfig struct {
	ServerAddr  string `mapstructure:"server_addr"`
	NamespaceID string `mapstructure:"namespace_id"`
	DataID      string `mapstructure:"data_id"`
	Group       string `mapstructure:"group"`
	Username    string `mapstructure:"username"`
	Password    string `mapstructure:"password"`
	TimeoutMs   uint64 `mapstructure:"timeout_ms"`
	LogDir      string `mapstructure:"log_dir"`
	CacheDir    string `mapstructure:"cache_dir"`
	LogLevel    string `mapstructure:"log_level"`
}

// MySQLConfig MySQL 数据库配置
type MySQLConfig struct {
	Host string `json:"host" yaml:"host"`
	Pass string `json:"pass" yaml:"pass"`
	Port int    `json:"post" yaml:"post"` // 注意：原配置中是 "post"，这里保持一致
	Data string `json:"data" yaml:"data"`
}

// RedisConfig Redis 配置
type RedisConfig struct {
	Host string `json:"host" yaml:"host"`
	Pass string `json:"pass" yaml:"pass"`
	Port int    `json:"post" yaml:"post"` // 注意：原配置中是 "post"，这里保持一致
}

// AppConfig 应用配置（从 Nacos 读取）
type AppConfig struct {
	MySQL MySQLConfig `json:"mysql" yaml:"mysql"`
	Redis RedisConfig `json:"redis" yaml:"redis"`
}

// Config 全局配置管理器
type Config struct {
	Nacos       NacosConfig
	App         AppConfig
	nacosClient config_client.IConfigClient
	viper       *viper.Viper
}

var GlobalConfig *Config

// InitConfig 初始化配置
func InitConfig(configPath string) (*Config, error) {
	cfg := &Config{}

	// 1. 读取本地 Nacos 连接配置
	v := viper.New()
	v.SetConfigFile(configPath)
	v.SetConfigType("yaml")

	if err := v.ReadInConfig(); err != nil {
		return nil, fmt.Errorf("读取配置文件失败: %w", err)
	}

	if err := v.UnmarshalKey("nacos", &cfg.Nacos); err != nil {
		return nil, fmt.Errorf("解析 Nacos 配置失败: %w", err)
	}

	cfg.viper = v

	// 2. 连接 Nacos 配置中心
	if err := cfg.connectNacos(); err != nil {
		return nil, fmt.Errorf("连接 Nacos 失败: %w", err)
	}

	// 3. 从 Nacos 读取应用配置
	if err := cfg.loadAppConfigFromNacos(); err != nil {
		return nil, fmt.Errorf("从 Nacos 加载配置失败: %w", err)
	}

	GlobalConfig = cfg
	return cfg, nil
}

// connectNacos 连接 Nacos 配置中心
func (c *Config) connectNacos() error {
	// 解析服务器地址
	serverConfigs := []constant.ServerConfig{
		{
			IpAddr: "14.103.179.166",
			Port:   8848,
		},
	}

	// 客户端配置
	clientConfig := constant.ClientConfig{
		NamespaceId:         c.Nacos.NamespaceID,
		TimeoutMs:           c.Nacos.TimeoutMs,
		NotLoadCacheAtStart: true,
		LogDir:              c.Nacos.LogDir,
		CacheDir:            c.Nacos.CacheDir,
		LogLevel:            c.Nacos.LogLevel,
		Username:            c.Nacos.Username,
		Password:            c.Nacos.Password,
	}

	// 创建配置客户端
	configClient, err := clients.NewConfigClient(
		vo.NacosClientParam{
			ClientConfig:  &clientConfig,
			ServerConfigs: serverConfigs,
		},
	)

	if err != nil {
		return fmt.Errorf("创建 Nacos 客户端失败: %w", err)
	}

	c.nacosClient = configClient
	log.Println("✅ Nacos 配置中心连接成功")
	return nil
}

// loadAppConfigFromNacos 从 Nacos 加载应用配置
func (c *Config) loadAppConfigFromNacos() error {
	// 获取配置内容
	content, err := c.nacosClient.GetConfig(vo.ConfigParam{
		DataId: c.Nacos.DataID,
		Group:  c.Nacos.Group,
	})

	if err != nil {
		return fmt.Errorf("获取 Nacos 配置失败: %w", err)
	}

	log.Printf("📥 从 Nacos 读取到配置内容:\n%s\n", content)

	// 解析 JSON 配置
	if err := json.Unmarshal([]byte(content), &c.App); err != nil {
		// 如果 JSON 解析失败，尝试 YAML 解析
		if yamlErr := yaml.Unmarshal([]byte(content), &c.App); yamlErr != nil {
			return fmt.Errorf("解析配置失败 (JSON: %v, YAML: %v)", err, yamlErr)
		}
	}

	log.Println("✅ 应用配置加载成功")
	return nil
}

// ListenConfigChange 监听配置变化
func (c *Config) ListenConfigChange(callback func(config AppConfig)) error {
	err := c.nacosClient.ListenConfig(vo.ConfigParam{
		DataId: c.Nacos.DataID,
		Group:  c.Nacos.Group,
		OnChange: func(namespace, group, dataId, data string) {
			log.Printf("🔄 配置发生变化, DataId: %s, Group: %s\n", dataId, group)
			log.Printf("新配置内容:\n%s\n", data)

			var newConfig AppConfig
			if err := json.Unmarshal([]byte(data), &newConfig); err != nil {
				if yamlErr := yaml.Unmarshal([]byte(data), &newConfig); yamlErr != nil {
					log.Printf("❌ 解析新配置失败: %v", err)
					return
				}
			}

			c.App = newConfig
			if callback != nil {
				callback(newConfig)
			}
		},
	})

	if err != nil {
		return fmt.Errorf("监听配置变化失败: %w", err)
	}

	log.Println("✅ 开始监听配置变化")
	return nil
}

// GetMySQLDSN 获取 MySQL 连接字符串
func (c *Config) GetMySQLDSN() string {
	return fmt.Sprintf("%s:%s@tcp(%s:%d)/%s?charset=utf8mb4&parseTime=True&loc=Local",
		"root", // 用户名（需要根据实际情况配置）
		c.App.MySQL.Pass,
		c.App.MySQL.Host,
		c.App.MySQL.Port,
		c.App.MySQL.Data,
	)
}

// GetRedisAddr 获取 Redis 连接地址
func (c *Config) GetRedisAddr() string {
	return fmt.Sprintf("%s:%d", c.App.Redis.Host, c.App.Redis.Port)
}

// GetRedisPassword 获取 Redis 密码
func (c *Config) GetRedisPassword() string {
	return c.App.Redis.Pass
}

// PrintConfig 打印当前配置（用于调试）
func (c *Config) PrintConfig() {
	fmt.Println("\n========== 当前配置信息 ==========")
	fmt.Printf("MySQL:\n")
	fmt.Printf("  Host: %s\n", c.App.MySQL.Host)
	fmt.Printf("  Port: %d\n", c.App.MySQL.Port)
	fmt.Printf("  Database: %s\n", c.App.MySQL.Data)
	fmt.Printf("  Password: %s\n", maskPassword(c.App.MySQL.Pass))
	fmt.Printf("\nRedis:\n")
	fmt.Printf("  Host: %s\n", c.App.Redis.Host)
	fmt.Printf("  Port: %d\n", c.App.Redis.Port)
	fmt.Printf("  Password: %s\n", maskPassword(c.App.Redis.Pass))
	fmt.Println("===================================")
}

// maskPassword 隐藏密码（仅显示前后各2位）
func maskPassword(password string) string {
	if len(password) <= 4 {
		return "****"
	}
	return password[:2] + "****" + password[len(password)-2:]
}
