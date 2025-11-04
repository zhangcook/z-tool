package services

import (
	"context"
	"fmt"
	"strings"
	"sync"
	"time"

	"z-TOOL/database"

	"github.com/mojocn/base64Captcha"
)

// CaptchaService 图片验证码服务
type CaptchaService struct {
	store base64Captcha.Store
}

// NewCaptchaService 创建验证码服务
func NewCaptchaService() *CaptchaService {
	// 优先使用 Redis，如果 Redis 不可用则使用内存存储
	redisStore := NewRedisCaptchaStore()

	// 测试 Redis 是否可用
	if database.RedisClient != nil {
		ctx, cancel := context.WithTimeout(context.Background(), 1*time.Second)
		defer cancel()
		if err := database.RedisClient.Ping(ctx).Err(); err == nil {
			// Redis 可用，使用 Redis 存储
			return &CaptchaService{
				store: redisStore,
			}
		}
	}

	// Redis 不可用，使用内存存储
	return &CaptchaService{
		store: NewMemoryCaptchaStore(),
	}
}

// GenerateCaptcha 生成图片验证码
func (s *CaptchaService) GenerateCaptcha() (id, b64s string, err error) {
	// 配置验证码参数
	driver := base64Captcha.NewDriverDigit(
		80,  // height
		240, // width
		4,   // length 验证码长度
		0.7, // maxSkew 最大倾斜度
		80,  // dotCount 干扰点数量
	)

	// 也可以使用其他类型的验证码
	// driver := base64Captcha.NewDriverString(
	// 	80, 240, 0, 0, 4, "1234567890abcdef", nil, nil, []string{"wqy-microhei.ttc"},
	// )

	captcha := base64Captcha.NewCaptcha(driver, s.store)

	// 生成验证码
	id, b64s, answer, err := captcha.Generate()
	if err != nil {
		return "", "", fmt.Errorf("生成验证码失败: %w", err)
	}

	// answer 是验证码的答案，已经存储在 store 中，这里不需要返回
	_ = answer

	// base64Captcha 库返回的 b64s 已经包含 "data:image/png;base64," 前缀
	// 确保只返回 base64 数据部分（不含前缀），让 app.go 统一添加前缀
	if strings.HasPrefix(b64s, "data:image/png;base64,") {
		b64s = strings.TrimPrefix(b64s, "data:image/png;base64,")
	}

	return id, b64s, nil
}

// VerifyCaptcha 验证验证码
func (s *CaptchaService) VerifyCaptcha(id, answer string) bool {
	// 验证并清除验证码
	return s.store.Verify(id, answer, true)
}

// RedisCaptchaStore 基于 Redis 的验证码存储
type RedisCaptchaStore struct {
	expiration time.Duration
}

// NewRedisCaptchaStore 创建 Redis 验证码存储
func NewRedisCaptchaStore() *RedisCaptchaStore {
	return &RedisCaptchaStore{
		expiration: 5 * time.Minute, // 5分钟有效期
	}
}

// Set 设置验证码
func (s *RedisCaptchaStore) Set(id string, value string) error {
	// 检查 Redis 是否可用
	if database.RedisClient == nil {
		return fmt.Errorf("Redis 未初始化")
	}

	ctx := context.Background()
	key := fmt.Sprintf("captcha:%s", id)
	return database.RedisClient.Set(ctx, key, value, s.expiration).Err()
}

// Get 获取验证码
func (s *RedisCaptchaStore) Get(id string, clear bool) string {
	// 检查 Redis 是否可用
	if database.RedisClient == nil {
		return ""
	}

	ctx := context.Background()
	key := fmt.Sprintf("captcha:%s", id)

	value, err := database.RedisClient.Get(ctx, key).Result()
	if err != nil {
		return ""
	}

	if clear {
		database.RedisClient.Del(ctx, key)
	}

	return value
}

// Verify 验证验证码
func (s *RedisCaptchaStore) Verify(id, answer string, clear bool) bool {
	value := s.Get(id, clear)
	return value != "" && value == answer
}

// MemoryCaptchaStore 基于内存的验证码存储（备用方案）
type MemoryCaptchaStore struct {
	mu         sync.RWMutex
	data       map[string]string
	expires    map[string]time.Time
	expiration time.Duration
}

// NewMemoryCaptchaStore 创建内存验证码存储
func NewMemoryCaptchaStore() *MemoryCaptchaStore {
	store := &MemoryCaptchaStore{
		data:       make(map[string]string),
		expires:    make(map[string]time.Time),
		expiration: 5 * time.Minute,
	}

	// 启动清理协程
	go store.cleanup()

	return store
}

// cleanup 定期清理过期验证码
func (s *MemoryCaptchaStore) cleanup() {
	ticker := time.NewTicker(1 * time.Minute)
	defer ticker.Stop()

	for range ticker.C {
		now := time.Now()
		s.mu.Lock()
		for id, expire := range s.expires {
			if now.After(expire) {
				delete(s.data, id)
				delete(s.expires, id)
			}
		}
		s.mu.Unlock()
	}
}

// Set 设置验证码
func (s *MemoryCaptchaStore) Set(id string, value string) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	s.data[id] = value
	s.expires[id] = time.Now().Add(s.expiration)
	return nil
}

// Get 获取验证码
func (s *MemoryCaptchaStore) Get(id string, clear bool) string {
	s.mu.RLock()
	defer s.mu.RUnlock()

	// 检查是否过期
	if expire, ok := s.expires[id]; ok {
		if time.Now().After(expire) {
			// 已过期，清理
			s.mu.RUnlock()
			s.mu.Lock()
			delete(s.data, id)
			delete(s.expires, id)
			s.mu.Unlock()
			s.mu.RLock()
			return ""
		}
	}

	value := s.data[id]

	if clear {
		s.mu.RUnlock()
		s.mu.Lock()
		delete(s.data, id)
		delete(s.expires, id)
		s.mu.Unlock()
		s.mu.RLock()
	}

	return value
}

// Verify 验证验证码
func (s *MemoryCaptchaStore) Verify(id, answer string, clear bool) bool {
	value := s.Get(id, clear)
	return value != "" && value == answer
}
