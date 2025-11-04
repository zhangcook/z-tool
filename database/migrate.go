package database

import (
	"log"
	"z-TOOL/models"
)

// AutoMigrate 自动迁移数据库表
func AutoMigrate() error {
	log.Println("🔄 开始数据库迁移...")

	// 自动迁移所有模型
	err := DB.AutoMigrate(
		&models.User{},
		&models.VerificationCode{},
		&models.LoginLog{},
		&models.PasswordResetRequest{},
		&models.PasswordResetLog{},
		&models.Version{},
	)

	if err != nil {
		log.Printf("❌ 数据库迁移失败: %v", err)
		return err
	}

	log.Println("✅ 数据库迁移完成")
	return nil
}

// CreateInitialData 创建初始数据（可选）
func CreateInitialData() error {
	log.Println("🔄 检查初始数据...")

	// 检查是否已有管理员账号
	var userCount int64
	DB.Model(&models.User{}).Count(&userCount)

	if userCount == 0 {
		log.Println("📝 创建默认管理员账号...")
		// 这里可以创建默认管理员账号
		// 注意：实际使用时应该加密密码
		log.Println("ℹ️  暂未创建默认账号，请通过注册页面创建")
	} else {
		log.Printf("ℹ️  数据库已有 %d 个用户", userCount)
	}

	// 检查是否已有版本信息
	var versionCount int64
	DB.Model(&models.Version{}).Count(&versionCount)

	if versionCount == 0 {
		log.Println("📝 创建初始版本信息...")
		initialVersion := &models.Version{
			Version:       "1.1",
			VersionCode:   110,
			VersionName:   "z-TOOL v1.1",
			Status:        1, // 正常
			Description:   "z-TOOL 个人工具箱 v1.1 版本",
			UpdateContent: "• 用户认证系统\n• 机器码绑定\n• 密码重置功能\n• 自动登录功能\n• 版本管理系统",
			DownloadURL:   "",
			NewVersionID:  0,
			IsForceUpdate: false,
			ReleaseDate:   "2025-11-04",
			// 登录界面配置
			LoginBgType:   "gradient",
			LoginBgURL:    "",
			LoginBgColor1: "#667eea",
			LoginBgColor2: "#764ba2",
		}

		if err := DB.Create(initialVersion).Error; err != nil {
			log.Printf("⚠️  创建初始版本失败: %v", err)
		} else {
			log.Println("✅ 初始版本创建成功: v1.1")
		}
	} else {
		log.Printf("ℹ️  数据库已有 %d 个版本", versionCount)
	}

	return nil
}




