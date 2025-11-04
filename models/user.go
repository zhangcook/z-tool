package models

import (
	"time"

	"gorm.io/gorm"
)

// User 用户模型
type User struct {
	ID        uint           `gorm:"primarykey;comment:用户ID" json:"id"`
	CreatedAt time.Time      `gorm:"comment:创建时间" json:"created_at"`
	UpdatedAt time.Time      `gorm:"comment:更新时间" json:"updated_at"`
	DeletedAt gorm.DeletedAt `gorm:"index;comment:删除时间" json:"-"`

	// 基本信息
	Username    string `gorm:"uniqueIndex;size:50;not null;comment:用户名" json:"username"`
	Email       string `gorm:"uniqueIndex;size:100;comment:邮箱地址" json:"email"`
	Phone       string `gorm:"uniqueIndex;size:20;comment:手机号码" json:"phone"`
	Password    string `gorm:"size:255;not null;comment:登录密码(bcrypt加密)" json:"-"`
	MachineCode string `gorm:"uniqueIndex;size:100;not null;comment:设备机器码(唯一标识)" json:"-"`

	// 账号状态
	Status       int        `gorm:"default:1;comment:账号状态(1:正常 0:禁用 3:管理员)" json:"status"`
	IsLocked     bool       `gorm:"default:false;comment:是否锁定" json:"is_locked"`
	LockedUntil  *time.Time `gorm:"comment:锁定截止时间" json:"locked_until"`
	LoginAttempt int        `gorm:"default:0;comment:登录失败次数" json:"-"`
	LastLoginAt  *time.Time `gorm:"comment:最后登录时间" json:"last_login_at"`
	LastLoginIP  string     `gorm:"size:50;comment:最后登录IP地址" json:"last_login_ip"`

	// 扩展信息
	Avatar   string `gorm:"size:500;comment:用户头像URL" json:"avatar"`
	Nickname string `gorm:"size:50;comment:用户昵称" json:"nickname"`
	Gender   int    `gorm:"default:0;comment:性别(0:未知 1:男 2:女)" json:"gender"`
	Birthday string `gorm:"size:20;comment:生日日期" json:"birthday"`
	Bio      string `gorm:"size:500;comment:个人简介" json:"bio"`
}

// TableName 指定表名
func (User) TableName() string {
	return "users"
}

// UserRegisterRequest 用户注册请求
type UserRegisterRequest struct {
	Username    string `json:"username" binding:"required,min=3,max=20"` // 用户名 3-20字符
	Password    string `json:"password" binding:"required,min=8,max=50"` // 密码 8-50字符
	Email       string `json:"email" binding:"omitempty,email"`          // 邮箱（可选）
	Phone       string `json:"phone" binding:"omitempty,min=11,max=11"`  // 手机号（可选）
	MachineCode string `json:"machine_code" binding:"required,min=10"`   // 机器码（必填，至少10字符）
	Captcha     string `json:"captcha" binding:"required"`               // 图片验证码
	CaptchaID   string `json:"captcha_id" binding:"required"`            // 验证码ID
}

// UserLoginRequest 用户登录请求
type UserLoginRequest struct {
	Account   string `json:"account" binding:"required"`    // 账号（用户名/邮箱/手机号）
	Password  string `json:"password" binding:"required"`   // 密码
	Remember  bool   `json:"remember"`                      // 记住密码
	Captcha   string `json:"captcha" binding:"required"`    // 图片验证码
	CaptchaID string `json:"captcha_id" binding:"required"` // 验证码ID
}

// UserResponse 用户响应（隐藏敏感信息）
type UserResponse struct {
	ID          uint       `json:"id"`
	Username    string     `json:"username"`
	Email       string     `json:"email"`
	Phone       string     `json:"phone"`
	Avatar      string     `json:"avatar"`
	Nickname    string     `json:"nickname"`
	Gender      int        `json:"gender"`
	Birthday    string     `json:"birthday"`
	Bio         string     `json:"bio"`
	Status      int        `json:"status"`
	LastLoginAt *time.Time `json:"last_login_at"`
	CreatedAt   time.Time  `json:"created_at"`
}

// ToResponse 转换为响应格式
func (u *User) ToResponse() *UserResponse {
	return &UserResponse{
		ID:          u.ID,
		Username:    u.Username,
		Email:       u.Email,
		Phone:       u.Phone,
		Avatar:      u.Avatar,
		Nickname:    u.Nickname,
		Gender:      u.Gender,
		Birthday:    u.Birthday,
		Bio:         u.Bio,
		Status:      u.Status,
		LastLoginAt: u.LastLoginAt,
		CreatedAt:   u.CreatedAt,
	}
}

// VerificationCode 验证码模型
type VerificationCode struct {
	ID        uint      `gorm:"primarykey;comment:验证码ID"`
	CreatedAt time.Time `gorm:"comment:创建时间"`

	Type      string    `gorm:"size:20;not null;comment:验证码类型(email/phone)"`
	Target    string    `gorm:"size:100;not null;comment:目标地址(邮箱或手机号)"`
	Code      string    `gorm:"size:10;not null;comment:验证码内容"`
	ExpiresAt time.Time `gorm:"not null;comment:过期时间"`
	IsUsed    bool      `gorm:"default:false;comment:是否已使用"`
	Purpose   string    `gorm:"size:20;comment:用途(register/reset_password/login)"`
}

// TableName 指定表名
func (VerificationCode) TableName() string {
	return "verification_codes"
}

// LoginLog 登录日志
type LoginLog struct {
	ID        uint      `gorm:"primarykey;comment:日志ID"`
	CreatedAt time.Time `gorm:"comment:登录时间"`

	UserID    uint   `gorm:"index;not null;comment:用户ID"`
	Username  string `gorm:"size:50;not null;comment:用户名"`
	IP        string `gorm:"size:50;comment:登录IP地址"`
	UserAgent string `gorm:"size:500;comment:浏览器User Agent"`
	Success   bool   `gorm:"default:false;comment:登录是否成功"`
	Message   string `gorm:"size:200;comment:登录消息"`
}

// TableName 指定表名
func (LoginLog) TableName() string {
	return "login_logs"
}

// PasswordResetRequest 密码重置申请模型
type PasswordResetRequest struct {
	ID        uint      `gorm:"primarykey;comment:申请ID" json:"id"`
	CreatedAt time.Time `gorm:"comment:申请时间" json:"created_at"`
	UpdatedAt time.Time `gorm:"comment:更新时间" json:"updated_at"`

	UserID   uint   `gorm:"index;not null;comment:用户ID" json:"user_id"`
	Username string `gorm:"size:50;not null;comment:用户名" json:"username"`
	Email    string `gorm:"size:100;comment:用户邮箱" json:"email"`
	Phone    string `gorm:"size:20;comment:用户手机号" json:"phone"`
	Reason   string `gorm:"size:500;comment:申请理由" json:"reason"`
	Status   int    `gorm:"default:0;index;comment:申请状态(0:待审核 1:已批准 2:已拒绝 3:已使用)" json:"status"`
	AdminID  uint   `gorm:"index;comment:审批管理员ID" json:"admin_id"`
	AdminMsg string `gorm:"size:500;comment:管理员审批备注" json:"admin_msg"`
	NewPass  string `gorm:"size:255;comment:新密码(加密)" json:"-"`
}

// TableName 指定表名
func (PasswordResetRequest) TableName() string {
	return "password_reset_requests"
}

// PasswordResetLog 密码重置记录
type PasswordResetLog struct {
	ID        uint      `gorm:"primarykey;comment:日志ID" json:"id"`
	CreatedAt time.Time `gorm:"comment:重置时间" json:"created_at"`

	UserID     uint   `gorm:"index;not null;comment:用户ID" json:"user_id"`
	Username   string `gorm:"size:50;not null;comment:用户名" json:"username"`
	ResetType  string `gorm:"size:20;not null;comment:重置类型(admin/email/phone/contact_verify)" json:"reset_type"`
	OperatorID uint   `gorm:"index;comment:操作人ID(管理员ID)" json:"operator_id"`
	IP         string `gorm:"size:50;comment:操作IP地址" json:"ip"`
	Success    bool   `gorm:"default:false;comment:操作是否成功" json:"success"`
	Message    string `gorm:"size:200;comment:操作消息" json:"message"`
}

// TableName 指定表名
func (PasswordResetLog) TableName() string {
	return "password_reset_logs"
}

// Version 版本信息模型
type Version struct {
	ID        uint      `gorm:"primarykey;comment:版本ID" json:"id"`
	CreatedAt time.Time `gorm:"comment:创建时间" json:"created_at"`
	UpdatedAt time.Time `gorm:"comment:更新时间" json:"updated_at"`

	Version       string `gorm:"size:20;uniqueIndex;not null;comment:版本号(如1.0,1.1)" json:"version"`
	VersionCode   int    `gorm:"uniqueIndex;not null;comment:版本代码(用于比较,如100,110)" json:"version_code"`
	VersionName   string `gorm:"size:50;comment:版本名称" json:"version_name"`
	Status        int    `gorm:"default:1;index;comment:版本状态(1:正常 2:停用 3:旧版本)" json:"status"`
	Description   string `gorm:"type:text;comment:版本描述" json:"description"`
	UpdateContent string `gorm:"type:text;comment:更新内容" json:"update_content"`
	DownloadURL   string `gorm:"size:500;comment:下载链接" json:"download_url"`
	NewVersionID  uint   `gorm:"index;comment:新版本ID(当前版本为旧版本时指向新版本)" json:"new_version_id"`
	IsForceUpdate bool   `gorm:"default:false;comment:是否强制更新" json:"is_force_update"`
	ReleaseDate   string `gorm:"size:20;comment:发布日期" json:"release_date"`

	// 登录界面配置
	LoginBgType   string `gorm:"size:20;default:gradient;comment:登录背景类型(gradient:渐变/image:图片/video:视频)" json:"login_bg_type"`
	LoginBgURL    string `gorm:"size:500;comment:登录背景URL(图片或视频链接)" json:"login_bg_url"`
	LoginBgColor1 string `gorm:"size:20;default:#667eea;comment:登录背景渐变色1" json:"login_bg_color1"`
	LoginBgColor2 string `gorm:"size:20;default:#764ba2;comment:登录背景渐变色2" json:"login_bg_color2"`
}

// TableName 指定表名
func (Version) TableName() string {
	return "versions"
}

// ForgotPasswordRequest 忘记密码请求（申请管理员重置）
type ForgotPasswordRequest struct {
	Account   string `json:"account" binding:"required"`               // 账号（用户名/邮箱/手机号）
	Reason    string `json:"reason" binding:"required,min=10,max=500"` // 申请原因
	Captcha   string `json:"captcha" binding:"required"`               // 图片验证码
	CaptchaID string `json:"captcha_id" binding:"required"`            // 验证码ID
}

// ResetPasswordByCodeRequest 通过验证码重置密码请求
type ResetPasswordByCodeRequest struct {
	Account     string `json:"account" binding:"required"`                   // 账号（邮箱/手机号）
	Code        string `json:"code" binding:"required,len=6"`                // 验证码
	NewPassword string `json:"new_password" binding:"required,min=8,max=50"` // 新密码
	Captcha     string `json:"captcha" binding:"required"`                   // 图片验证码
	CaptchaID   string `json:"captcha_id" binding:"required"`                // 验证码ID
}

// SendResetCodeRequest 发送重置密码验证码请求
type SendResetCodeRequest struct {
	Account   string `json:"account" binding:"required"`                // 账号（邮箱/手机号）
	Type      string `json:"type" binding:"required,oneof=email phone"` // 类型：email 或 phone
	Captcha   string `json:"captcha" binding:"required"`                // 图片验证码
	CaptchaID string `json:"captcha_id" binding:"required"`             // 验证码ID
}

// AdminResetPasswordRequest 管理员重置密码请求
type AdminResetPasswordRequest struct {
	RequestID uint   `json:"request_id" binding:"required"`         // 重置申请ID
	Approve   bool   `json:"approve" binding:"required"`            // 是否批准
	AdminMsg  string `json:"admin_msg" binding:"omitempty,max=500"` // 管理员备注
}

// VerifyContactAndResetRequest 验证联系方式并重置密码请求（通过机器码）
type VerifyContactAndResetRequest struct {
	Account     string `json:"account" binding:"required"`                   // 邮箱或手机号
	Type        string `json:"type" binding:"required,oneof=email phone"`    // 类型：email 或 phone
	MachineCode string `json:"machine_code" binding:"required,min=10"`       // 机器码
	NewPassword string `json:"new_password" binding:"required,min=8,max=50"` // 新密码
	Captcha     string `json:"captcha" binding:"required"`                   // 图片验证码
	CaptchaID   string `json:"captcha_id" binding:"required"`                // 验证码ID
}

// CheckResetRequestStatusRequest 查询重置申请状态请求
type CheckResetRequestStatusRequest struct {
	Account   string `json:"account" binding:"required"`    // 账号（用户名/邮箱/手机号）
	Captcha   string `json:"captcha" binding:"required"`    // 图片验证码
	CaptchaID string `json:"captcha_id" binding:"required"` // 验证码ID
}

// SetPasswordAfterApprovalRequest 审批通过后设置密码请求
type SetPasswordAfterApprovalRequest struct {
	RequestID   uint   `json:"request_id" binding:"required"`                // 申请ID
	Account     string `json:"account" binding:"required"`                   // 账号
	NewPassword string `json:"new_password" binding:"required,min=8,max=50"` // 新密码
	Captcha     string `json:"captcha" binding:"required"`                   // 图片验证码
	CaptchaID   string `json:"captcha_id" binding:"required"`                // 验证码ID
}

// UpdateUserProfileRequest 更新用户资料请求
type UpdateUserProfileRequest struct {
	Nickname string `json:"nickname" binding:"omitempty,max=50"` // 昵称
	Avatar   string `json:"avatar" binding:"omitempty,max=500"`  // 头像URL
	Gender   int    `json:"gender" binding:"omitempty,oneof=0 1 2"` // 性别：0-未知，1-男，2-女
	Birthday string `json:"birthday" binding:"omitempty,max=20"` // 生日
	Bio      string `json:"bio" binding:"omitempty,max=500"`     // 个人简介
}

// UpdatePasswordRequest 修改密码请求
type UpdatePasswordRequest struct {
	OldPassword string `json:"old_password" binding:"required"`              // 旧密码
	NewPassword string `json:"new_password" binding:"required,min=8,max=50"` // 新密码
}
