package services

import (
	"errors"
	"fmt"
	"math/rand"
	"time"

	"z-TOOL/database"
	"z-TOOL/models"

	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"
)

var (
	ErrResetRequestNotFound    = errors.New("重置申请不存在")
	ErrResetRequestProcessed   = errors.New("该申请已处理")
	ErrInvalidVerificationCode = errors.New("验证码无效或已过期")
	ErrUserHasNoContact        = errors.New("该账号未绑定邮箱或手机号")
	ErrNoAdminPermission       = errors.New("无管理员权限")
)

const (
	CodeExpireDuration = 10 * time.Minute // 验证码有效期
	CodeLength         = 6                // 验证码长度
)

type PasswordResetService struct{}

func NewPasswordResetService() *PasswordResetService {
	return &PasswordResetService{}
}

// RequestPasswordReset 申请管理员重置密码
func (s *PasswordResetService) RequestPasswordReset(req *models.ForgotPasswordRequest) error {
	// 查找用户
	var user models.User
	err := database.DB.Where("username = ? OR email = ? OR phone = ?",
		req.Account, req.Account, req.Account).First(&user).Error

	if err != nil {
		if err == gorm.ErrRecordNotFound {
			return ErrUserNotFound
		}
		return err
	}

	// 检查是否有待审核或已批准未使用的申请
	var existingRequest models.PasswordResetRequest
	err = database.DB.Where("user_id = ? AND status IN (?)", user.ID, []int{0, 1}).
		Order("created_at DESC").
		First(&existingRequest).Error

	if err == nil {
		// 存在未完成的申请
		if existingRequest.Status == 0 {
			return errors.New("您已有待审核的重置申请，请等待管理员处理")
		} else if existingRequest.Status == 1 {
			return errors.New("您的申请已被批准，请通过\"查询申请状态\"来设置新密码")
		}
	}

	// 创建重置申请
	resetRequest := &models.PasswordResetRequest{
		UserID:   user.ID,
		Username: user.Username,
		Email:    user.Email,
		Phone:    user.Phone,
		Reason:   req.Reason,
		Status:   0, // 待审核
	}

	if err := database.DB.Create(resetRequest).Error; err != nil {
		return fmt.Errorf("创建重置申请失败: %w", err)
	}

	// 记录日志
	s.recordResetLog(user.ID, user.Username, "admin_request", 0, "", true, "申请管理员重置密码")

	return nil
}

// SendResetCode 发送重置密码验证码
func (s *PasswordResetService) SendResetCode(req *models.SendResetCodeRequest) error {
	// 查找用户
	var user models.User
	var err error

	if req.Type == "email" {
		err = database.DB.Where("email = ?", req.Account).First(&user).Error
	} else {
		err = database.DB.Where("phone = ?", req.Account).First(&user).Error
	}

	if err != nil {
		if err == gorm.ErrRecordNotFound {
			return ErrUserNotFound
		}
		return err
	}

	// 检查用户是否绑定了该联系方式
	if req.Type == "email" && user.Email == "" {
		return errors.New("该账号未绑定邮箱")
	}
	if req.Type == "phone" && user.Phone == "" {
		return errors.New("该账号未绑定手机号")
	}

	// 生成验证码
	code := generateVerificationCode()

	// 保存验证码到数据库
	verificationCode := &models.VerificationCode{
		Type:      req.Type,
		Target:    req.Account,
		Code:      code,
		ExpiresAt: time.Now().Add(CodeExpireDuration),
		IsUsed:    false,
		Purpose:   "reset_password",
	}

	if err := database.DB.Create(verificationCode).Error; err != nil {
		return fmt.Errorf("保存验证码失败: %w", err)
	}

	// 发送验证码
	if req.Type == "email" {
		// TODO: 实现邮箱发送
		fmt.Printf("📧 发送邮箱验证码到 %s: %s\n", req.Account, code)
		// 这里应该调用邮件服务发送验证码
		// err = emailService.SendCode(req.Account, code)
	} else {
		// TODO: 实现短信发送
		fmt.Printf("📱 发送短信验证码到 %s: %s\n", req.Account, code)
		// 这里应该调用短信服务发送验证码
		// err = smsService.SendCode(req.Account, code)
	}

	return nil
}

// VerifyContactAndResetPassword 验证联系方式并重置密码（通过机器码验证）
func (s *PasswordResetService) VerifyContactAndResetPassword(req *models.VerifyContactAndResetRequest, ip string) error {
	// 根据机器码和邮箱/手机号查找用户
	var user models.User
	var err error

	if req.Type == "email" {
		// 验证：机器码 + 邮箱必须同时匹配
		err = database.DB.Where("machine_code = ? AND email = ?", req.MachineCode, req.Account).First(&user).Error
	} else {
		// 验证：机器码 + 手机号必须同时匹配
		err = database.DB.Where("machine_code = ? AND phone = ?", req.MachineCode, req.Account).First(&user).Error
	}

	if err != nil {
		if err == gorm.ErrRecordNotFound {
			s.recordResetLog(0, "", "contact_verify", 0, ip, false, "联系方式与机器码不匹配")
			return errors.New("邮箱/手机号与当前设备不匹配，无法重置密码")
		}
		return err
	}

	// 检查用户是否绑定了该联系方式
	if req.Type == "email" && user.Email == "" {
		s.recordResetLog(user.ID, user.Username, "contact_verify", 0, ip, false, "账号未绑定邮箱")
		return errors.New("该账号未绑定邮箱")
	}
	if req.Type == "phone" && user.Phone == "" {
		s.recordResetLog(user.ID, user.Username, "contact_verify", 0, ip, false, "账号未绑定手机号")
		return errors.New("该账号未绑定手机号")
	}

	// 加密新密码
	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(req.NewPassword), bcrypt.DefaultCost)
	if err != nil {
		return fmt.Errorf("密码加密失败: %w", err)
	}

	// 更新密码
	if err := database.DB.Model(&user).Update("password", string(hashedPassword)).Error; err != nil {
		return fmt.Errorf("更新密码失败: %w", err)
	}

	// 记录日志
	resetType := "email_verify"
	if req.Type == "phone" {
		resetType = "phone_verify"
	}
	s.recordResetLog(user.ID, user.Username, resetType, 0, ip, true, "通过联系方式验证重置密码成功")

	return nil
}

// ResetPasswordByCode 通过验证码重置密码（保留旧方法兼容性）
func (s *PasswordResetService) ResetPasswordByCode(req *models.ResetPasswordByCodeRequest, ip string) error {
	// 查找用户
	var user models.User
	err := database.DB.Where("email = ? OR phone = ?", req.Account, req.Account).First(&user).Error

	if err != nil {
		if err == gorm.ErrRecordNotFound {
			return ErrUserNotFound
		}
		return err
	}

	// 验证验证码
	var verificationCode models.VerificationCode
	err = database.DB.Where("target = ? AND code = ? AND purpose = ? AND is_used = ?",
		req.Account, req.Code, "reset_password", false).
		Order("created_at DESC").First(&verificationCode).Error

	if err != nil {
		if err == gorm.ErrRecordNotFound {
			s.recordResetLog(user.ID, user.Username, "code", 0, ip, false, "验证码错误")
			return ErrInvalidVerificationCode
		}
		return err
	}

	// 检查验证码是否过期
	if time.Now().After(verificationCode.ExpiresAt) {
		s.recordResetLog(user.ID, user.Username, "code", 0, ip, false, "验证码已过期")
		return errors.New("验证码已过期")
	}

	// 加密新密码
	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(req.NewPassword), bcrypt.DefaultCost)
	if err != nil {
		return fmt.Errorf("密码加密失败: %w", err)
	}

	// 更新密码
	if err := database.DB.Model(&user).Update("password", string(hashedPassword)).Error; err != nil {
		return fmt.Errorf("更新密码失败: %w", err)
	}

	// 标记验证码为已使用
	database.DB.Model(&verificationCode).Update("is_used", true)

	// 记录日志
	resetType := "email"
	if verificationCode.Type == "phone" {
		resetType = "phone"
	}
	s.recordResetLog(user.ID, user.Username, resetType, 0, ip, true, "通过验证码重置密码成功")

	return nil
}

// AdminResetPassword 管理员审批密码重置
func (s *PasswordResetService) AdminResetPassword(req *models.AdminResetPasswordRequest, adminID uint) error {
	// 查找重置申请
	var resetRequest models.PasswordResetRequest
	err := database.DB.First(&resetRequest, req.RequestID).Error

	if err != nil {
		if err == gorm.ErrRecordNotFound {
			return ErrResetRequestNotFound
		}
		return err
	}

	// 检查申请状态
	if resetRequest.Status != 0 {
		return ErrResetRequestProcessed
	}

	// 查找用户
	var user models.User
	if err := database.DB.First(&user, resetRequest.UserID).Error; err != nil {
		return ErrUserNotFound
	}

	// 更新申请状态
	if req.Approve {
		// 批准：只更新申请状态，不直接重置密码
		// 用户需要自己查看状态后设置新密码
		updates := map[string]interface{}{
			"status":    1,
			"admin_id":  adminID,
			"admin_msg": req.AdminMsg,
		}
		database.DB.Model(&resetRequest).Updates(updates)

		// 记录日志
		s.recordResetLog(user.ID, user.Username, "admin_approve", adminID, "", true, "管理员批准重置密码申请")
	} else {
		// 拒绝
		updates := map[string]interface{}{
			"status":    2,
			"admin_id":  adminID,
			"admin_msg": req.AdminMsg,
		}
		database.DB.Model(&resetRequest).Updates(updates)

		// 记录日志
		s.recordResetLog(user.ID, user.Username, "admin_reject", adminID, "", false, "管理员拒绝重置密码申请")
	}

	return nil
}

// GetPendingResetRequests 获取待审核的重置申请（管理员）
func (s *PasswordResetService) GetPendingResetRequests(adminID uint) ([]models.PasswordResetRequest, error) {
	// 检查是否是管理员
	var admin models.User
	if err := database.DB.First(&admin, adminID).Error; err != nil {
		return nil, err
	}

	if admin.Status != 3 { // 假设 status=3 是管理员
		return nil, ErrNoAdminPermission
	}

	var requests []models.PasswordResetRequest
	err := database.DB.Where("status = ?", 0).Order("created_at DESC").Find(&requests).Error

	return requests, err
}

// GetUserResetRequests 获取用户的重置申请历史
func (s *PasswordResetService) GetUserResetRequests(userID uint) ([]models.PasswordResetRequest, error) {
	var requests []models.PasswordResetRequest
	err := database.DB.Where("user_id = ?", userID).Order("created_at DESC").Find(&requests).Error

	return requests, err
}

// GetUserLatestResetRequest 获取用户最新的重置申请（通过账号查询）
func (s *PasswordResetService) GetUserLatestResetRequest(account string) (*models.PasswordResetRequest, error) {
	// 查找用户
	var user models.User
	err := database.DB.Where("username = ? OR email = ? OR phone = ?",
		account, account, account).First(&user).Error

	if err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, ErrUserNotFound
		}
		return nil, err
	}

	// 获取用户最新的申请
	var request models.PasswordResetRequest
	err = database.DB.Where("user_id = ?", user.ID).
		Order("created_at DESC").
		First(&request).Error

	if err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, errors.New("未找到重置申请")
		}
		return nil, err
	}

	return &request, nil
}

// SetPasswordAfterApproval 用户在审批通过后设置新密码
func (s *PasswordResetService) SetPasswordAfterApproval(requestID uint, account, newPassword, ip string) error {
	// 查找重置申请
	var resetRequest models.PasswordResetRequest
	err := database.DB.First(&resetRequest, requestID).Error

	if err != nil {
		if err == gorm.ErrRecordNotFound {
			return ErrResetRequestNotFound
		}
		return err
	}

	// 检查申请状态：必须是已批准(status=1)
	if resetRequest.Status != 1 {
		if resetRequest.Status == 0 {
			return errors.New("申请尚未审核，请等待管理员处理")
		} else if resetRequest.Status == 2 {
			return errors.New("申请已被拒绝，无法重置密码")
		} else if resetRequest.Status == 3 {
			return errors.New("该申请已使用，无法重复使用")
		}
		return errors.New("申请状态异常")
	}

	// 查找用户
	var user models.User
	err = database.DB.Where("username = ? OR email = ? OR phone = ?",
		account, account, account).First(&user).Error

	if err != nil {
		if err == gorm.ErrRecordNotFound {
			return ErrUserNotFound
		}
		return err
	}

	// 验证申请是否属于该用户
	if resetRequest.UserID != user.ID {
		return errors.New("申请与账号不匹配")
	}

	// 加密新密码
	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(newPassword), bcrypt.DefaultCost)
	if err != nil {
		return fmt.Errorf("密码加密失败: %w", err)
	}

	// 更新用户密码
	if err := database.DB.Model(&user).Update("password", string(hashedPassword)).Error; err != nil {
		return fmt.Errorf("更新密码失败: %w", err)
	}

	// 标记申请为已使用(status=3)
	database.DB.Model(&resetRequest).Update("status", 3)

	// 记录日志
	s.recordResetLog(user.ID, user.Username, "admin_approved_reset", 0, ip, true, "用户使用审批通过的申请重置密码")

	return nil
}

// recordResetLog 记录密码重置日志
func (s *PasswordResetService) recordResetLog(userID uint, username, resetType string, operatorID uint, ip string, success bool, message string) {
	log := &models.PasswordResetLog{
		UserID:     userID,
		Username:   username,
		ResetType:  resetType,
		OperatorID: operatorID,
		IP:         ip,
		Success:    success,
		Message:    message,
	}
	database.DB.Create(log)
}

// generateVerificationCode 生成验证码
func generateVerificationCode() string {
	rand.Seed(time.Now().UnixNano())
	code := ""
	for i := 0; i < CodeLength; i++ {
		code += fmt.Sprintf("%d", rand.Intn(10))
	}
	return code
}

// CheckUserIsAdmin 检查用户是否是管理员
func (s *PasswordResetService) CheckUserIsAdmin(userID uint) bool {
	var user models.User
	if err := database.DB.First(&user, userID).Error; err != nil {
		return false
	}
	return user.Status == 3 // 假设 status=3 是管理员
}
