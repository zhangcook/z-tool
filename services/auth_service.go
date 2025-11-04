package services

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"
	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"
	"z-TOOL/database"
	"z-TOOL/models"
)

var (
	ErrUserNotFound      = errors.New("用户不存在")
	ErrPasswordIncorrect = errors.New("密码错误")
	ErrUserLocked        = errors.New("账号已被锁定")
	ErrUserDisabled      = errors.New("账号已被禁用")
	ErrUsernameExists    = errors.New("用户名已存在")
	ErrEmailExists       = errors.New("邮箱已存在")
	ErrPhoneExists       = errors.New("手机号已存在")
	ErrCodeInvalid       = errors.New("验证码无效或已过期")
	ErrCodeExpired       = errors.New("验证码已过期")
)

const (
	MaxLoginAttempts = 5               // 最大登录尝试次数
	LockDuration     = 15 * time.Minute // 锁定时长
	SessionDuration  = 24 * time.Hour   // Session 有效期
	RememberDuration = 30 * 24 * time.Hour // 记住密码有效期
)

type AuthService struct{}

func NewAuthService() *AuthService {
	return &AuthService{}
}

// Register 用户注册
func (s *AuthService) Register(req *models.UserRegisterRequest) (*models.User, error) {
	// 检查用户名是否存在
	var existUser models.User
	if err := database.DB.Where("username = ?", req.Username).First(&existUser).Error; err == nil {
		return nil, ErrUsernameExists
	}

	// 检查邮箱是否存在
	if req.Email != "" {
		if err := database.DB.Where("email = ?", req.Email).First(&existUser).Error; err == nil {
			return nil, ErrEmailExists
		}
	}

	// 检查手机号是否存在
	if req.Phone != "" {
		if err := database.DB.Where("phone = ?", req.Phone).First(&existUser).Error; err == nil {
			return nil, ErrPhoneExists
		}
	}

	// 加密密码
	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(req.Password), bcrypt.DefaultCost)
	if err != nil {
		return nil, fmt.Errorf("密码加密失败: %w", err)
	}

	// 创建用户
	user := &models.User{
		Username: req.Username,
		Email:    req.Email,
		Phone:    req.Phone,
		Password: string(hashedPassword),
		Status:   1,
		Nickname: req.Username, // 默认昵称为用户名
	}

	if err := database.DB.Create(user).Error; err != nil {
		return nil, fmt.Errorf("创建用户失败: %w", err)
	}

	return user, nil
}

// Login 用户登录
func (s *AuthService) Login(req *models.UserLoginRequest, ip string) (*models.User, string, error) {
	// 查找用户（支持用户名/邮箱/手机号登录）
	var user models.User
	err := database.DB.Where("username = ? OR email = ? OR phone = ?",
		req.Account, req.Account, req.Account).First(&user).Error

	if err != nil {
		if err == gorm.ErrRecordNotFound {
			s.recordLoginLog(0, req.Account, ip, false, "用户不存在")
			return nil, "", ErrUserNotFound
		}
		return nil, "", err
	}

	// 检查账号是否被锁定
	if user.IsLocked && user.LockedUntil != nil && time.Now().Before(*user.LockedUntil) {
		s.recordLoginLog(user.ID, user.Username, ip, false, "账号已锁定")
		return nil, "", ErrUserLocked
	}

	// 检查账号是否被禁用
	if user.Status == 0 {
		s.recordLoginLog(user.ID, user.Username, ip, false, "账号已禁用")
		return nil, "", ErrUserDisabled
	}

	// 验证密码
	if err := bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(req.Password)); err != nil {
		// 密码错误，增加失败次数
		user.LoginAttempt++
		if user.LoginAttempt >= MaxLoginAttempts {
			user.IsLocked = true
			lockedUntil := time.Now().Add(LockDuration)
			user.LockedUntil = &lockedUntil
		}
		database.DB.Save(&user)
		s.recordLoginLog(user.ID, user.Username, ip, false, "密码错误")
		return nil, "", ErrPasswordIncorrect
	}

	// 登录成功，重置失败次数
	user.LoginAttempt = 0
	user.IsLocked = false
	now := time.Now()
	user.LastLoginAt = &now
	user.LastLoginIP = ip
	database.DB.Save(&user)

	// 创建 Session
	sessionDuration := SessionDuration
	if req.Remember {
		sessionDuration = RememberDuration
	}

	sessionID, err := s.CreateSession(&user, sessionDuration)
	if err != nil {
		return nil, "", fmt.Errorf("创建 Session 失败: %w", err)
	}

	s.recordLoginLog(user.ID, user.Username, ip, true, "登录成功")

	return &user, sessionID, nil
}

// CreateSession 创建 Session
func (s *AuthService) CreateSession(user *models.User, duration time.Duration) (string, error) {
	sessionID := uuid.New().String()
	ctx := context.Background()

	// 将用户信息存储到 Redis
	key := fmt.Sprintf("session:%s", sessionID)
	value := fmt.Sprintf("%d", user.ID)

	if err := database.RedisClient.Set(ctx, key, value, duration).Err(); err != nil {
		return "", err
	}

	return sessionID, nil
}

// GetUserBySession 根据 Session 获取用户
func (s *AuthService) GetUserBySession(sessionID string) (*models.User, error) {
	ctx := context.Background()
	key := fmt.Sprintf("session:%s", sessionID)

	userID, err := database.RedisClient.Get(ctx, key).Result()
	if err != nil {
		return nil, errors.New("Session 无效或已过期")
	}

	var user models.User
	if err := database.DB.First(&user, userID).Error; err != nil {
		return nil, err
	}

	return &user, nil
}

// Logout 退出登录
func (s *AuthService) Logout(sessionID string) error {
	ctx := context.Background()
	key := fmt.Sprintf("session:%s", sessionID)

	return database.RedisClient.Del(ctx, key).Err()
}

// 移除了邮箱/短信验证码相关方法，改用图片验证码

// recordLoginLog 记录登录日志
func (s *AuthService) recordLoginLog(userID uint, username, ip string, success bool, message string) {
	log := &models.LoginLog{
		UserID:   userID,
		Username: username,
		IP:       ip,
		Success:  success,
		Message:  message,
	}
	database.DB.Create(log)
}

// HashPassword 加密密码
func (s *AuthService) HashPassword(password string) (string, error) {
	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return "", err
	}
	return string(hashedPassword), nil
}

// CheckPassword 验证密码
func (s *AuthService) CheckPassword(hashedPassword, password string) bool {
	err := bcrypt.CompareHashAndPassword([]byte(hashedPassword), []byte(password))
	return err == nil
}

// UpdateUserProfile 更新用户资料
func (s *AuthService) UpdateUserProfile(userID uint, updates map[string]interface{}) error {
	var user models.User
	if err := database.DB.First(&user, userID).Error; err != nil {
		return ErrUserNotFound
	}

	// 只允许更新部分字段
	allowedFields := map[string]bool{
		"nickname": true,
		"avatar":   true,
		"gender":   true,
		"birthday": true,
		"bio":      true,
	}

	// 过滤只允许的字段
	filteredUpdates := make(map[string]interface{})
	for key, value := range updates {
		if allowedFields[key] {
			filteredUpdates[key] = value
		}
	}

	return database.DB.Model(&user).Updates(filteredUpdates).Error
}

// UpdatePassword 修改密码
func (s *AuthService) UpdatePassword(userID uint, oldPassword, newPassword string) error {
	var user models.User
	if err := database.DB.First(&user, userID).Error; err != nil {
		return ErrUserNotFound
	}

	// 验证旧密码
	if err := bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(oldPassword)); err != nil {
		return ErrPasswordIncorrect
	}

	// 加密新密码
	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(newPassword), bcrypt.DefaultCost)
	if err != nil {
		return fmt.Errorf("密码加密失败: %w", err)
	}

	return database.DB.Model(&user).Update("password", string(hashedPassword)).Error
}

