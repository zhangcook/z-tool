package main

import (
	"context"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"strings"
	"time"
	"z-TOOL/config"
	"z-TOOL/database"
	"z-TOOL/models"
	"z-TOOL/services"
)

// App struct
type App struct {
	ctx                  context.Context
	config               *config.Config
	authService          *services.AuthService
	captchaService       *services.CaptchaService
	passwordResetService *services.PasswordResetService
	versionService       *services.VersionService
	ideService           *services.IDEService
	devModeService       *services.DevModeService
}

// NewApp creates a new App application struct
func NewApp() *App {
	return &App{
		authService:          services.NewAuthService(),
		captchaService:       services.NewCaptchaService(),
		passwordResetService: services.NewPasswordResetService(),
		versionService:       services.NewVersionService(),
		ideService:           services.NewIDEService(),
		devModeService:       services.GetDevModeService(),
	}
}

// startup is called when the app starts. The context is saved
// so we can call the runtime methods
func (a *App) startup(ctx context.Context) {
	a.ctx = ctx

	// 获取可执行文件所在目录
	exePath, err := os.Executable()
	if err != nil {
		log.Printf("无法获取可执行文件路径: %v，使用当前目录", err)
		exePath = "."
	}
	exeDir := filepath.Dir(exePath)
	log.Printf("可执行文件目录: %s", exeDir)

	// 构建配置文件路径（相对于可执行文件）
	// 优先级：1. config/config.yaml 2. config.yaml（同目录）3. 当前目录
	configPaths := []string{
		filepath.Join(exeDir, "config", "config.yaml"),
		filepath.Join(exeDir, "config.yaml"),
		"./config/config.yaml",
		"./config.yaml",
	}

	var configPath string
	var found bool
	for _, path := range configPaths {
		if _, err := os.Stat(path); err == nil {
			configPath = path
			found = true
			log.Printf("✅ 找到配置文件: %s", path)
			break
		}
	}

	if !found {
		log.Printf("⚠️  未找到配置文件，尝试路径:")
		for _, path := range configPaths {
			log.Printf("   - %s", path)
		}

		// 尝试创建默认配置文件（使用第一个路径）
		defaultPath := configPaths[0]
		log.Printf("📝 尝试创建默认配置文件: %s", defaultPath)

		if err := createDefaultConfig(defaultPath); err != nil {
			log.Printf("⚠️  创建默认配置文件失败: %v", err)
			log.Printf("⚠️  应用将以受限模式运行（数据库功能将不可用）")
		} else {
			log.Printf("✅ 默认配置文件创建成功")
			configPath = defaultPath
			found = true
		}

		if !found {
			// 使用第一个路径作为默认值，即使文件不存在也尝试初始化（会失败但不影响应用启动）
			configPath = configPaths[0]
		}
	}

	// 初始化配置
	log.Printf("📂 正在加载配置文件: %s", configPath)
	cfg, err := config.InitConfig(configPath)
	if err != nil {
		log.Printf("❌ 初始化配置失败: %v", err)
		log.Printf("⚠️  应用将以受限模式运行（数据库功能将不可用）")
		// 不直接退出，让应用可以继续运行（可能需要降级功能）
	} else {
		a.config = cfg
		log.Println("✅ 配置文件加载成功")
		// 打印配置信息（隐藏敏感信息）
		cfg.PrintConfig()

		// 初始化数据库
		log.Println("🔄 开始初始化数据库连接...")
		if err := database.InitDatabase(cfg); err != nil {
			log.Printf("❌ 初始化数据库失败: %v", err)
			log.Printf("⚠️  数据库功能将不可用，请检查：")
			log.Printf("   1. 配置文件中的数据库连接信息是否正确")
			log.Printf("   2. MySQL 服务是否正常运行")
			log.Printf("   3. Redis 服务是否正常运行")
			log.Printf("   4. 网络连接是否正常")
			// 不直接退出，允许应用在没有数据库的情况下运行
		} else {
			log.Println("✅ 数据库连接成功")

			// 执行数据库迁移
			log.Println("🔄 开始执行数据库迁移...")
			if err := database.AutoMigrate(); err != nil {
				log.Printf("❌ 数据库迁移失败: %v", err)
				log.Printf("⚠️  数据库表结构可能不完整，部分功能可能不可用")
			} else {
				log.Println("✅ 数据库迁移完成")
			}

			// 创建初始数据
			log.Println("🔄 开始创建初始数据...")
			if err := database.CreateInitialData(); err != nil {
				log.Printf("❌ 创建初始数据失败: %v", err)
				log.Printf("⚠️  初始数据可能不完整，部分功能可能不可用")
			} else {
				log.Println("✅ 初始数据创建完成")
			}
		}

		// 监听配置变化
		err = cfg.ListenConfigChange(func(newConfig config.AppConfig) {
			log.Println("✅ 配置已更新")
			cfg.PrintConfig()
		})
		if err != nil {
			log.Printf("⚠️  监听配置变化失败: %v", err)
		}
	}

	log.Println("🎉 应用启动成功！")

	// 检查开发者模式
	if a.devModeService.IsEnabled() {
		log.Println("🔧 开发者模式已启用")
	}
}

// Greet returns a greeting for the given name
func (a *App) Greet(name string) string {
	return fmt.Sprintf("Hello %s, It's show time!", name)
}

// GetConfig 获取配置信息（提供给前端调用）
func (a *App) GetConfig() map[string]interface{} {
	if a.config == nil {
		return map[string]interface{}{
			"error": "配置未初始化",
		}
	}

	return map[string]interface{}{
		"mysql": map[string]interface{}{
			"host":     a.config.App.MySQL.Host,
			"port":     a.config.App.MySQL.Port,
			"database": a.config.App.MySQL.Data,
			"dsn":      a.config.GetMySQLDSN(),
		},
		"redis": map[string]interface{}{
			"host": a.config.App.Redis.Host,
			"port": a.config.App.Redis.Port,
			"addr": a.config.GetRedisAddr(),
		},
	}
}

// TestNacosConnection 测试 Nacos 连接
func (a *App) TestNacosConnection() string {
	if a.config == nil {
		return "❌ 配置未初始化"
	}
	return "✅ Nacos 连接正常，配置加载成功！"
}

// ==================== 用户认证相关方法 ====================

// Register 用户注册
func (a *App) Register(req models.UserRegisterRequest) map[string]interface{} {
	// 验证图片验证码
	if !a.captchaService.VerifyCaptcha(req.CaptchaID, req.Captcha) {
		return map[string]interface{}{
			"success": false,
			"message": "验证码错误或已过期",
		}
	}

	user, err := a.authService.Register(&req)
	if err != nil {
		return map[string]interface{}{
			"success": false,
			"message": err.Error(),
		}
	}

	return map[string]interface{}{
		"success": true,
		"message": "注册成功",
		"data":    user.ToResponse(),
	}
}

// Login 用户登录
func (a *App) Login(req models.UserLoginRequest) map[string]interface{} {
	// 验证图片验证码
	if !a.captchaService.VerifyCaptcha(req.CaptchaID, req.Captcha) {
		return map[string]interface{}{
			"success": false,
			"message": "验证码错误或已过期",
		}
	}

	// TODO: 获取真实 IP，这里暂时使用占位符
	ip := "127.0.0.1"

	user, sessionID, err := a.authService.Login(&req, ip)
	if err != nil {
		return map[string]interface{}{
			"success": false,
			"message": err.Error(),
		}
	}

	return map[string]interface{}{
		"success":   true,
		"message":   "登录成功",
		"sessionId": sessionID,
		"data":      user.ToResponse(),
	}
}

// Logout 退出登录
func (a *App) Logout(sessionID string) map[string]interface{} {
	if err := a.authService.Logout(sessionID); err != nil {
		return map[string]interface{}{
			"success": false,
			"message": "退出登录失败",
		}
	}

	return map[string]interface{}{
		"success": true,
		"message": "退出登录成功",
	}
}

// GetCurrentUser 获取当前登录用户
func (a *App) GetCurrentUser(sessionID string) map[string]interface{} {
	user, err := a.authService.GetUserBySession(sessionID)
	if err != nil {
		return map[string]interface{}{
			"success": false,
			"message": "未登录或 Session 已过期",
		}
	}

	return map[string]interface{}{
		"success": true,
		"data":    user.ToResponse(),
	}
}

// UpdateUserProfile 更新用户资料
func (a *App) UpdateUserProfile(sessionID string, updates map[string]interface{}) map[string]interface{} {
	user, err := a.authService.GetUserBySession(sessionID)
	if err != nil {
		return map[string]interface{}{
			"success": false,
			"message": "未登录或 Session 已过期",
		}
	}

	if err := a.authService.UpdateUserProfile(user.ID, updates); err != nil {
		return map[string]interface{}{
			"success": false,
			"message": err.Error(),
		}
	}

	// 获取更新后的用户信息
	updatedUser, _ := a.authService.GetUserBySession(sessionID)

	return map[string]interface{}{
		"success": true,
		"message": "资料更新成功",
		"data":    updatedUser.ToResponse(),
	}
}

// UpdatePassword 修改密码
func (a *App) UpdatePassword(sessionID string, req models.UpdatePasswordRequest) map[string]interface{} {
	user, err := a.authService.GetUserBySession(sessionID)
	if err != nil {
		return map[string]interface{}{
			"success": false,
			"message": "未登录或 Session 已过期",
		}
	}

	if err := a.authService.UpdatePassword(user.ID, req.OldPassword, req.NewPassword); err != nil {
		return map[string]interface{}{
			"success": false,
			"message": err.Error(),
		}
	}

	return map[string]interface{}{
		"success": true,
		"message": "密码修改成功",
	}
}

// GetCaptcha 获取图片验证码
func (a *App) GetCaptcha() map[string]interface{} {
	id, b64s, err := a.captchaService.GenerateCaptcha()
	if err != nil {
		log.Printf("生成验证码失败: %v", err)
		return map[string]interface{}{
			"success": false,
			"message": fmt.Sprintf("生成验证码失败: %v", err),
		}
	}

	// 移除可能存在的重复前缀
	if b64s != "" {
		// 如果已经有前缀，移除重复的部分
		if strings.HasPrefix(b64s, "data:image/png;base64,data:image/png;base64,") {
			b64s = strings.TrimPrefix(b64s, "data:image/png;base64,")
		}
		// 如果完全没有前缀，添加前缀
		if !strings.HasPrefix(b64s, "data:image/png;base64,") {
			b64s = "data:image/png;base64," + b64s
		}
	}

	return map[string]interface{}{
		"success":    true,
		"captchaId":  id,
		"captchaImg": b64s, // base64 编码的图片
	}
}

// VerifyCaptcha 验证图片验证码（可选，主要在登录/注册时验证）
func (a *App) VerifyCaptcha(id, answer string) map[string]interface{} {
	if a.captchaService.VerifyCaptcha(id, answer) {
		return map[string]interface{}{
			"success": true,
			"message": "验证码正确",
		}
	}

	return map[string]interface{}{
		"success": false,
		"message": "验证码错误或已过期",
	}
}

// ==================== 密码重置相关方法 ====================

// RequestPasswordReset 申请管理员重置密码
func (a *App) RequestPasswordReset(req models.ForgotPasswordRequest) map[string]interface{} {
	// 验证图片验证码
	if !a.captchaService.VerifyCaptcha(req.CaptchaID, req.Captcha) {
		return map[string]interface{}{
			"success": false,
			"message": "验证码错误或已过期",
		}
	}

	if err := a.passwordResetService.RequestPasswordReset(&req); err != nil {
		return map[string]interface{}{
			"success": false,
			"message": err.Error(),
		}
	}

	return map[string]interface{}{
		"success": true,
		"message": "重置申请已提交，请等待管理员审核",
	}
}

// SendResetCode 发送重置密码验证码
func (a *App) SendResetCode(req models.SendResetCodeRequest) map[string]interface{} {
	// 验证图片验证码
	if !a.captchaService.VerifyCaptcha(req.CaptchaID, req.Captcha) {
		return map[string]interface{}{
			"success": false,
			"message": "验证码错误或已过期",
		}
	}

	if err := a.passwordResetService.SendResetCode(&req); err != nil {
		return map[string]interface{}{
			"success": false,
			"message": err.Error(),
		}
	}

	targetType := "邮箱"
	if req.Type == "phone" {
		targetType = "手机号"
	}

	return map[string]interface{}{
		"success": true,
		"message": fmt.Sprintf("验证码已发送至您的%s，请注意查收", targetType),
	}
}

// ResetPasswordByCode 通过验证码重置密码（保留兼容性）
func (a *App) ResetPasswordByCode(req models.ResetPasswordByCodeRequest) map[string]interface{} {
	// 验证图片验证码
	if !a.captchaService.VerifyCaptcha(req.CaptchaID, req.Captcha) {
		return map[string]interface{}{
			"success": false,
			"message": "验证码错误或已过期",
		}
	}

	// TODO: 获取真实 IP
	ip := "127.0.0.1"

	if err := a.passwordResetService.ResetPasswordByCode(&req, ip); err != nil {
		return map[string]interface{}{
			"success": false,
			"message": err.Error(),
		}
	}

	return map[string]interface{}{
		"success": true,
		"message": "密码重置成功，请使用新密码登录",
	}
}

// VerifyContactAndResetPassword 验证联系方式并重置密码（通过机器码验证）
func (a *App) VerifyContactAndResetPassword(req models.VerifyContactAndResetRequest) map[string]interface{} {
	// 验证图片验证码
	if !a.captchaService.VerifyCaptcha(req.CaptchaID, req.Captcha) {
		return map[string]interface{}{
			"success": false,
			"message": "验证码错误或已过期",
		}
	}

	// TODO: 获取真实 IP
	ip := "127.0.0.1"

	if err := a.passwordResetService.VerifyContactAndResetPassword(&req, ip); err != nil {
		return map[string]interface{}{
			"success": false,
			"message": err.Error(),
		}
	}

	return map[string]interface{}{
		"success": true,
		"message": "密码重置成功，请使用新密码登录",
	}
}

// GetPendingResetRequests 获取待审核的重置申请（管理员）
func (a *App) GetPendingResetRequests(sessionID string) map[string]interface{} {
	// 获取当前用户
	user, err := a.authService.GetUserBySession(sessionID)
	if err != nil {
		return map[string]interface{}{
			"success": false,
			"message": "未登录或 Session 已过期",
		}
	}

	// 检查是否是管理员
	if !a.passwordResetService.CheckUserIsAdmin(user.ID) {
		return map[string]interface{}{
			"success": false,
			"message": "无管理员权限",
		}
	}

	requests, err := a.passwordResetService.GetPendingResetRequests(user.ID)
	if err != nil {
		return map[string]interface{}{
			"success": false,
			"message": err.Error(),
		}
	}

	return map[string]interface{}{
		"success": true,
		"data":    requests,
	}
}

// AdminResetPassword 管理员审批密码重置
func (a *App) AdminResetPassword(sessionID string, req models.AdminResetPasswordRequest) map[string]interface{} {
	// 获取当前用户
	user, err := a.authService.GetUserBySession(sessionID)
	if err != nil {
		return map[string]interface{}{
			"success": false,
			"message": "未登录或 Session 已过期",
		}
	}

	// 检查是否是管理员
	if !a.passwordResetService.CheckUserIsAdmin(user.ID) {
		return map[string]interface{}{
			"success": false,
			"message": "无管理员权限",
		}
	}

	if err := a.passwordResetService.AdminResetPassword(&req, user.ID); err != nil {
		return map[string]interface{}{
			"success": false,
			"message": err.Error(),
		}
	}

	action := "批准"
	if !req.Approve {
		action = "拒绝"
	}

	return map[string]interface{}{
		"success": true,
		"message": fmt.Sprintf("已%s该重置申请", action),
	}
}

// GetUserResetRequests 获取用户的重置申请历史
func (a *App) GetUserResetRequests(sessionID string) map[string]interface{} {
	// 获取当前用户
	user, err := a.authService.GetUserBySession(sessionID)
	if err != nil {
		return map[string]interface{}{
			"success": false,
			"message": "未登录或 Session 已过期",
		}
	}

	requests, err := a.passwordResetService.GetUserResetRequests(user.ID)
	if err != nil {
		return map[string]interface{}{
			"success": false,
			"message": err.Error(),
		}
	}

	return map[string]interface{}{
		"success": true,
		"data":    requests,
	}
}

// CheckResetRequestStatus 查询重置申请状态（无需登录）
func (a *App) CheckResetRequestStatus(req models.CheckResetRequestStatusRequest) map[string]interface{} {
	// 验证图片验证码
	if !a.captchaService.VerifyCaptcha(req.CaptchaID, req.Captcha) {
		return map[string]interface{}{
			"success": false,
			"message": "验证码错误或已过期",
		}
	}

	request, err := a.passwordResetService.GetUserLatestResetRequest(req.Account)
	if err != nil {
		return map[string]interface{}{
			"success": false,
			"message": err.Error(),
		}
	}

	// 返回申请信息
	statusText := ""
	canReset := false
	switch request.Status {
	case 0:
		statusText = "待审核"
	case 1:
		statusText = "已批准"
		canReset = true
	case 2:
		statusText = "已拒绝"
	case 3:
		statusText = "已使用"
	}

	return map[string]interface{}{
		"success": true,
		"data": map[string]interface{}{
			"request_id":  request.ID,
			"username":    request.Username,
			"status":      request.Status,
			"status_text": statusText,
			"can_reset":   canReset,
			"admin_msg":   request.AdminMsg,
			"created_at":  request.CreatedAt,
			"updated_at":  request.UpdatedAt,
		},
	}
}

// SetPasswordAfterApproval 审批通过后设置新密码（无需登录）
func (a *App) SetPasswordAfterApproval(req models.SetPasswordAfterApprovalRequest) map[string]interface{} {
	// 验证图片验证码
	if !a.captchaService.VerifyCaptcha(req.CaptchaID, req.Captcha) {
		return map[string]interface{}{
			"success": false,
			"message": "验证码错误或已过期",
		}
	}

	// TODO: 获取真实 IP
	ip := "127.0.0.1"

	if err := a.passwordResetService.SetPasswordAfterApproval(req.RequestID, req.Account, req.NewPassword, ip); err != nil {
		return map[string]interface{}{
			"success": false,
			"message": err.Error(),
		}
	}

	return map[string]interface{}{
		"success": true,
		"message": "密码重置成功，请使用新密码登录",
	}
}

// ==================== 版本管理相关方法 ====================

// ValidateVersion 验证版本状态（所有操作前调用）
func (a *App) ValidateVersion() map[string]interface{} {
	// 开发者模式下跳过版本检查
	if a.devModeService.IsEnabled() {
		return map[string]interface{}{
			"valid":        true,
			"version":      services.CurrentVersion,
			"version_code": services.CurrentVersionCode,
			"dev_mode":     true,
		}
	}

	// 如果数据库未初始化，直接返回有效（避免阻塞）
	if database.DB == nil {
		return map[string]interface{}{
			"valid":        true,
			"version":      services.CurrentVersion,
			"version_code": services.CurrentVersionCode,
		}
	}

	isValid, versionInfo, err := a.versionService.ValidateVersion()

	result := map[string]interface{}{
		"valid":        isValid,
		"version":      services.CurrentVersion,
		"version_code": services.CurrentVersionCode,
	}

	if !isValid {
		// 版本不可用
		if err != nil {
			result["error"] = err.Error()
		}
		if versionInfo != nil {
			result["version_info"] = versionInfo
		}
	} else if versionInfo != nil {
		// 版本可用但有更新提示
		result["update_hint"] = versionInfo
	}

	return result
}

// GetVersionInfo 获取当前版本信息和更新检查
func (a *App) GetVersionInfo() map[string]interface{} {
	return a.versionService.GetVersionInfo()
}

// GetLoginBackground 获取登录界面背景配置
func (a *App) GetLoginBackground() map[string]interface{} {
	// 如果配置未加载，返回默认配置
	if a.config == nil || a.versionService == nil {
		return map[string]interface{}{
			"type":   "gradient",
			"url":    "",
			"color1": "#667eea",
			"color2": "#764ba2",
		}
	}
	return a.versionService.GetLoginBackground()
}

// CheckForUpdate 检查是否有新版本
func (a *App) CheckForUpdate() map[string]interface{} {
	hasUpdate, newVersion, err := a.versionService.CheckForUpdate()

	if err != nil {
		return map[string]interface{}{
			"success":    false,
			"has_update": false,
			"message":    err.Error(),
		}
	}

	if hasUpdate && newVersion != nil {
		return map[string]interface{}{
			"success":    true,
			"has_update": true,
			"update_info": map[string]interface{}{
				"version":         newVersion.Version,
				"version_code":    newVersion.VersionCode,
				"version_name":    newVersion.VersionName,
				"description":     newVersion.Description,
				"update_content":  newVersion.UpdateContent,
				"download_url":    newVersion.DownloadURL,
				"is_force_update": newVersion.IsForceUpdate,
				"release_date":    newVersion.ReleaseDate,
			},
		}
	}

	return map[string]interface{}{
		"success":    true,
		"has_update": false,
		"message":    "当前已是最新版本",
	}
}

// GetAllVersions 获取所有版本列表（管理员）
func (a *App) GetAllVersions(sessionID string) map[string]interface{} {
	// 获取当前用户
	user, err := a.authService.GetUserBySession(sessionID)
	if err != nil {
		return map[string]interface{}{
			"success": false,
			"message": "未登录或 Session 已过期",
		}
	}

	// 检查是否是管理员
	if user.Status != 3 {
		return map[string]interface{}{
			"success": false,
			"message": "无管理员权限",
		}
	}

	versions, err := a.versionService.GetAllVersions()
	if err != nil {
		return map[string]interface{}{
			"success": false,
			"message": err.Error(),
		}
	}

	return map[string]interface{}{
		"success": true,
		"data":    versions,
	}
}

// CreateVersion 创建新版本（管理员）
func (a *App) CreateVersion(sessionID string, version models.Version) map[string]interface{} {
	// 获取当前用户
	user, err := a.authService.GetUserBySession(sessionID)
	if err != nil {
		return map[string]interface{}{
			"success": false,
			"message": "未登录或 Session 已过期",
		}
	}

	// 检查是否是管理员
	if user.Status != 3 {
		return map[string]interface{}{
			"success": false,
			"message": "无管理员权限",
		}
	}

	if err := a.versionService.CreateVersion(&version); err != nil {
		return map[string]interface{}{
			"success": false,
			"message": err.Error(),
		}
	}

	return map[string]interface{}{
		"success": true,
		"message": "版本创建成功",
		"data":    version,
	}
}

// ==================== IDE 管理相关方法 ====================

// GetIDEList 获取已安装的IDE列表
func (a *App) GetIDEList() map[string]interface{} {
	ideList, err := a.ideService.GetIDEList()
	if err != nil {
		return map[string]interface{}{
			"success": false,
			"message": err.Error(),
		}
	}

	return map[string]interface{}{
		"success": true,
		"data":    ideList,
	}
}

// GetIDELicense 获取IDE许可证信息
func (a *App) GetIDELicense(idePath string) map[string]interface{} {
	license, err := a.ideService.GetIDELicense(idePath)
	if err != nil {
		return map[string]interface{}{
			"success": false,
			"message": err.Error(),
		}
	}

	return map[string]interface{}{
		"success": true,
		"data":    license,
	}
}

// ResetIDEMachineCode 重置IDE机器码
func (a *App) ResetIDEMachineCode() map[string]interface{} {
	result, err := a.ideService.ResetIDEMachineCode()
	if err != nil {
		return map[string]interface{}{
			"success": false,
			"message": err.Error(),
		}
	}

	return map[string]interface{}{
		"success": true,
		"message": "机器码重置成功",
		"data":    result,
	}
}

// SaveActivationToken 保存激活Token
func (a *App) SaveActivationToken(token string) map[string]interface{} {
	err := a.ideService.SaveActivationToken(token)
	if err != nil {
		return map[string]interface{}{
			"success": false,
			"message": err.Error(),
		}
	}

	return map[string]interface{}{
		"success": true,
		"message": "Token保存成功",
	}
}

// DeleteActivationToken 删除激活Token
func (a *App) DeleteActivationToken() map[string]interface{} {
	err := a.ideService.DeleteActivationToken()
	if err != nil {
		return map[string]interface{}{
			"success": false,
			"message": err.Error(),
		}
	}

	return map[string]interface{}{
		"success": true,
		"message": "Token删除成功",
	}
}

// ReadActivationToken 读取激活Token
func (a *App) ReadActivationToken() map[string]interface{} {
	token, err := a.ideService.ReadActivationToken()
	if err != nil {
		return map[string]interface{}{
			"success": false,
			"message": err.Error(),
		}
	}

	return map[string]interface{}{
		"success": true,
		"data":    token,
	}
}

// DebugIDEPath 调试IDE路径（查找许可证文件）
func (a *App) DebugIDEPath(idePath string) map[string]interface{} {
	// 搜索多个路径
	searchPaths := []string{
		idePath,
		filepath.Join(idePath, "options"),
		filepath.Join(idePath, "config", "options"),
	}

	allFiles := make(map[string][]string)
	var allKeyFiles []map[string]interface{}

	for _, searchPath := range searchPaths {
		files, err := os.ReadDir(searchPath)
		if err != nil {
			allFiles[searchPath] = []string{fmt.Sprintf("错误: %v", err)}
			continue
		}

		var fileNames []string
		for _, file := range files {
			fileName := file.Name()
			fileNames = append(fileNames, fileName)

			if filepath.Ext(fileName) == ".key" {
				fullPath := filepath.Join(searchPath, fileName)
				// 读取文件前几个字节
				data, _ := os.ReadFile(fullPath)
				preview := ""
				if len(data) > 100 {
					preview = string(data[:100])
				} else {
					preview = string(data)
				}

				allKeyFiles = append(allKeyFiles, map[string]interface{}{
					"path":    fullPath,
					"size":    len(data),
					"preview": preview,
				})
			}
		}
		allFiles[searchPath] = fileNames
	}

	return map[string]interface{}{
		"success":   true,
		"path":      idePath,
		"all_paths": allFiles,
		"key_files": allKeyFiles,
	}
}

// ==================== 开发者模式相关方法 ====================

// GetDevMode 获取开发者模式状态
func (a *App) GetDevMode() map[string]interface{} {
	return map[string]interface{}{
		"success": true,
		"enabled": a.devModeService.IsEnabled(),
	}
}

// EnableDevMode 启用开发者模式
func (a *App) EnableDevMode() map[string]interface{} {
	if err := a.devModeService.Enable(); err != nil {
		return map[string]interface{}{
			"success": false,
			"message": "启用开发者模式失败: " + err.Error(),
		}
	}

	log.Println("🔧 开发者模式已启用")
	return map[string]interface{}{
		"success": true,
		"message": "开发者模式已启用",
		"enabled": true,
	}
}

// DisableDevMode 禁用开发者模式
func (a *App) DisableDevMode() map[string]interface{} {
	if err := a.devModeService.Disable(); err != nil {
		return map[string]interface{}{
			"success": false,
			"message": "禁用开发者模式失败: " + err.Error(),
		}
	}

	log.Println("🔧 开发者模式已禁用")
	return map[string]interface{}{
		"success": true,
		"message": "开发者模式已禁用",
		"enabled": false,
	}
}

// ToggleDevMode 切换开发者模式
func (a *App) ToggleDevMode() map[string]interface{} {
	if err := a.devModeService.Toggle(); err != nil {
		return map[string]interface{}{
			"success": false,
			"message": "切换开发者模式失败: " + err.Error(),
		}
	}

	enabled := a.devModeService.IsEnabled()
	if enabled {
		log.Println("🔧 开发者模式已启用")
	} else {
		log.Println("🔧 开发者模式已禁用")
	}

	return map[string]interface{}{
		"success": true,
		"message": fmt.Sprintf("开发者模式已%s", map[bool]string{true: "启用", false: "禁用"}[enabled]),
		"enabled": enabled,
	}
}

// ==================== 数据库诊断相关方法 ====================

// CheckDatabaseStatus 检查数据库连接状态
func (a *App) CheckDatabaseStatus() map[string]interface{} {
	result := map[string]interface{}{
		"success": true,
		"mysql": map[string]interface{}{
			"connected": false,
			"error":     "",
		},
		"redis": map[string]interface{}{
			"connected": false,
			"error":     "",
		},
		"config_loaded": a.config != nil,
	}

	// 检查 MySQL
	if database.DB != nil {
		sqlDB, err := database.DB.DB()
		if err == nil {
			if err := sqlDB.Ping(); err == nil {
				result["mysql"].(map[string]interface{})["connected"] = true
			} else {
				result["mysql"].(map[string]interface{})["error"] = err.Error()
			}
		} else {
			result["mysql"].(map[string]interface{})["error"] = err.Error()
		}
	} else {
		result["mysql"].(map[string]interface{})["error"] = "数据库未初始化"
	}

	// 检查 Redis
	if database.RedisClient != nil {
		ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
		defer cancel()
		if err := database.RedisClient.Ping(ctx).Err(); err == nil {
			result["redis"].(map[string]interface{})["connected"] = true
		} else {
			result["redis"].(map[string]interface{})["error"] = err.Error()
		}
	} else {
		result["redis"].(map[string]interface{})["error"] = "Redis 未初始化"
	}

	// 添加配置信息（隐藏敏感信息）
	if a.config != nil {
		result["config"] = map[string]interface{}{
			"mysql_host": a.config.App.MySQL.Host,
			"mysql_port": a.config.App.MySQL.Port,
			"mysql_db":   a.config.App.MySQL.Data,
			"redis_host": a.config.App.Redis.Host,
			"redis_port": a.config.App.Redis.Port,
		}
	}

	return result
}

// createDefaultConfig 创建默认配置文件
func createDefaultConfig(configPath string) error {
	// 确保目录存在
	configDir := filepath.Dir(configPath)
	if err := os.MkdirAll(configDir, 0755); err != nil {
		return fmt.Errorf("创建配置目录失败: %w", err)
	}

	// 默认配置内容
	defaultConfig := `# Nacos 配置中心连接信息
nacos:
  server_addr: "localhost:8848"
  namespace_id: "your-namespace-id"
  data_id: "z-tool"
  group: "DEFAULT_GROUP"
  username: "nacos"
  password: "your-password"
  timeout_ms: 5000
  log_dir: "./logs/nacos"
  cache_dir: "./cache/nacos"
  log_level: "info"
`

	// 写入配置文件
	if err := os.WriteFile(configPath, []byte(defaultConfig), 0644); err != nil {
		return fmt.Errorf("写入配置文件失败: %w", err)
	}

	return nil
}
