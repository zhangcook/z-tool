package services

import (
	"errors"
	"fmt"

	"z-TOOL/database"
	"z-TOOL/models"
)

var (
	ErrVersionNotFound    = errors.New("版本不存在")
	ErrVersionDeprecated  = errors.New("当前版本已停用，请更新到最新版本")
	ErrVersionOld         = errors.New("当前版本过旧，请更新到最新版本")
	ErrVersionForceUpdate = errors.New("检测到强制更新，必须更新后才能继续使用")
)

const (
	CurrentVersion     = "1.1" // 当前版本号
	CurrentVersionCode = 110   // 当前版本代码
)

type VersionService struct{}

func NewVersionService() *VersionService {
	return &VersionService{}
}

// GetCurrentVersion 获取当前版本信息
func (s *VersionService) GetCurrentVersion() (*models.Version, error) {
	if database.DB == nil {
		return nil, fmt.Errorf("数据库未初始化")
	}

	var version models.Version
	err := database.DB.Where("version = ?", CurrentVersion).First(&version).Error

	if err != nil {
		// 如果找不到当前版本，尝试按版本代码查找
		err2 := database.DB.Where("version_code = ?", CurrentVersionCode).First(&version).Error
		if err2 != nil {
			return nil, fmt.Errorf("找不到当前版本 (version=%s, code=%d): %w", CurrentVersion, CurrentVersionCode, err)
		}
	}

	return &version, nil
}

// CheckForUpdate 检查是否有更新
func (s *VersionService) CheckForUpdate() (bool, *models.Version, error) {
	// 获取当前版本信息
	currentVersion, err := s.GetCurrentVersion()
	if err != nil {
		return false, nil, err
	}

	// 如果当前版本状态为旧版本(3)
	if currentVersion.Status == 3 && currentVersion.NewVersionID > 0 {
		// 获取新版本信息
		var newVersion models.Version
		err := database.DB.First(&newVersion, currentVersion.NewVersionID).Error
		if err != nil {
			return false, nil, err
		}

		// 检查新版本是否可用
		if newVersion.Status == 1 { // 1-正常
			return true, &newVersion, nil
		}
	}

	return false, nil, nil
}

// GetAllVersions 获取所有版本列表
func (s *VersionService) GetAllVersions() ([]models.Version, error) {
	var versions []models.Version
	err := database.DB.Order("version_code DESC").Find(&versions).Error

	return versions, err
}

// GetVersionByCode 根据版本代码获取版本信息
func (s *VersionService) GetVersionByCode(versionCode int) (*models.Version, error) {
	var version models.Version
	err := database.DB.Where("version_code = ?", versionCode).First(&version).Error

	if err != nil {
		return nil, err
	}

	return &version, nil
}

// GetLatestVersion 获取最新的正常版本
func (s *VersionService) GetLatestVersion() (*models.Version, error) {
	var version models.Version
	err := database.DB.Where("status = ?", 1).Order("version_code DESC").First(&version).Error

	if err != nil {
		return nil, err
	}

	return &version, nil
}

// CreateVersion 创建新版本（管理员功能）
func (s *VersionService) CreateVersion(version *models.Version) error {
	// 检查版本号是否已存在
	var existingVersion models.Version
	err := database.DB.Where("version = ?", version.Version).First(&existingVersion).Error
	if err == nil {
		return errors.New("该版本号已存在")
	}

	// 检查版本代码是否已存在
	err = database.DB.Where("version_code = ?", version.VersionCode).First(&existingVersion).Error
	if err == nil {
		return errors.New("该版本代码已存在")
	}

	return database.DB.Create(version).Error
}

// UpdateVersion 更新版本信息（管理员功能）
func (s *VersionService) UpdateVersion(versionID uint, updates map[string]interface{}) error {
	var version models.Version
	if err := database.DB.First(&version, versionID).Error; err != nil {
		return ErrVersionNotFound
	}

	return database.DB.Model(&version).Updates(updates).Error
}

// MarkAsOldVersion 标记版本为旧版本并指向新版本
func (s *VersionService) MarkAsOldVersion(oldVersionID, newVersionID uint) error {
	var oldVersion models.Version
	if err := database.DB.First(&oldVersion, oldVersionID).Error; err != nil {
		return errors.New("旧版本不存在")
	}

	var newVersion models.Version
	if err := database.DB.First(&newVersion, newVersionID).Error; err != nil {
		return errors.New("新版本不存在")
	}

	// 更新旧版本状态
	updates := map[string]interface{}{
		"status":         3, // 旧版本
		"new_version_id": newVersionID,
	}

	return database.DB.Model(&oldVersion).Updates(updates).Error
}

// GetVersionWithNewVersion 获取版本信息及其指向的新版本
func (s *VersionService) GetVersionWithNewVersion(versionID uint) (map[string]interface{}, error) {
	var version models.Version
	if err := database.DB.First(&version, versionID).Error; err != nil {
		return nil, ErrVersionNotFound
	}

	result := map[string]interface{}{
		"current_version": version,
		"has_update":      false,
		"new_version":     nil,
	}

	// 如果是旧版本且有新版本ID
	if version.Status == 3 && version.NewVersionID > 0 {
		var newVersion models.Version
		if err := database.DB.First(&newVersion, version.NewVersionID).Error; err == nil {
			result["has_update"] = true
			result["new_version"] = newVersion
		}
	}

	return result, nil
}

// ValidateVersion 验证当前版本是否可用（中间件）
func (s *VersionService) ValidateVersion() (bool, map[string]interface{}, error) {
	// 检查数据库连接是否可用
	if database.DB == nil {
		// 数据库未初始化，允许通过（可能是配置问题，不影响基本功能）
		return true, nil, nil
	}

	// 获取当前版本信息
	currentVersion, err := s.GetCurrentVersion()
	if err != nil {
		// 如果数据库中没有当前版本记录，允许通过（可能是首次启动）
		// 或者数据库连接失败，也允许通过（避免阻塞）
		return true, nil, nil
	}

	// 检查版本状态
	switch currentVersion.Status {
	case 1:
		// 正常版本，允许使用
		return true, nil, nil

	case 2:
		// 停用版本，禁止使用
		return false, map[string]interface{}{
			"reason":      "version_deprecated",
			"message":     "当前版本已停用，请联系管理员或下载最新版本",
			"status":      2,
			"status_text": "已停用",
		}, ErrVersionDeprecated

	case 3:
		// 旧版本，检查是否有新版本
		if currentVersion.NewVersionID > 0 {
			var newVersion models.Version
			if err := database.DB.First(&newVersion, currentVersion.NewVersionID).Error; err == nil {
				// 检查是否强制更新
				if currentVersion.IsForceUpdate || newVersion.IsForceUpdate {
					// 强制更新，禁止使用
					return false, map[string]interface{}{
						"reason":         "force_update",
						"message":        "检测到强制更新，必须更新后才能继续使用",
						"status":         3,
						"status_text":    "旧版本（强制更新）",
						"is_force":       true,
						"new_version":    newVersion.Version,
						"version_name":   newVersion.VersionName,
						"download_url":   newVersion.DownloadURL,
						"update_content": newVersion.UpdateContent,
					}, ErrVersionForceUpdate
				} else {
					// 非强制更新，允许使用但返回更新提示
					return true, map[string]interface{}{
						"reason":         "version_old",
						"message":        "发现新版本，建议更新",
						"status":         3,
						"status_text":    "旧版本",
						"is_force":       false,
						"new_version":    newVersion.Version,
						"version_name":   newVersion.VersionName,
						"download_url":   newVersion.DownloadURL,
						"update_content": newVersion.UpdateContent,
					}, nil
				}
			}
		}
		// 没有新版本信息，禁止使用
		return false, map[string]interface{}{
			"reason":      "version_old_no_update",
			"message":     "当前版本过旧且未配置新版本，请联系管理员",
			"status":      3,
			"status_text": "旧版本",
		}, ErrVersionOld

	default:
		// 未知状态
		return false, map[string]interface{}{
			"reason":      "version_unknown",
			"message":     "版本状态异常，请联系管理员",
			"status":      currentVersion.Status,
			"status_text": "未知状态",
		}, errors.New("版本状态异常")
	}
}

// GetVersionInfo 获取完整的版本信息（包含更新提示）
func (s *VersionService) GetVersionInfo() map[string]interface{} {
	result := map[string]interface{}{
		"current_version": CurrentVersion,
		"version_code":    CurrentVersionCode,
		"has_update":      false,
		"update_info":     nil,
	}

	// 检查更新
	hasUpdate, newVersion, err := s.CheckForUpdate()
	if err == nil && hasUpdate {
		result["has_update"] = true
		result["update_info"] = map[string]interface{}{
			"version":         newVersion.Version,
			"version_code":    newVersion.VersionCode,
			"version_name":    newVersion.VersionName,
			"description":     newVersion.Description,
			"update_content":  newVersion.UpdateContent,
			"download_url":    newVersion.DownloadURL,
			"is_force_update": newVersion.IsForceUpdate,
			"release_date":    newVersion.ReleaseDate,
		}
	}

	return result
}

// GetLoginBackground 获取登录界面背景配置
func (s *VersionService) GetLoginBackground() map[string]interface{} {
	// 如果数据库未初始化，返回默认配置
	if database.DB == nil {
		return map[string]interface{}{
			"type":   "gradient",
			"url":    "",
			"color1": "#667eea",
			"color2": "#764ba2",
		}
	}

	// 获取当前版本信息
	currentVersion, err := s.GetCurrentVersion()
	if err != nil {
		// 如果当前版本不存在，尝试获取最新版本
		latestVersion, latestErr := s.GetLatestVersion()
		if latestErr != nil {
			// 如果也获取不到最新版本，返回默认配置
			return map[string]interface{}{
				"type":   "gradient",
				"url":    "",
				"color1": "#667eea",
				"color2": "#764ba2",
			}
		}
		// 使用最新版本的背景配置
		return map[string]interface{}{
			"type":   latestVersion.LoginBgType,
			"url":    latestVersion.LoginBgURL,
			"color1": latestVersion.LoginBgColor1,
			"color2": latestVersion.LoginBgColor2,
		}
	}

	// 确保字段有默认值
	bgType := currentVersion.LoginBgType
	if bgType == "" {
		bgType = "gradient"
	}

	bgColor1 := currentVersion.LoginBgColor1
	if bgColor1 == "" {
		bgColor1 = "#667eea"
	}

	bgColor2 := currentVersion.LoginBgColor2
	if bgColor2 == "" {
		bgColor2 = "#764ba2"
	}

	return map[string]interface{}{
		"type":   bgType,
		"url":    currentVersion.LoginBgURL,
		"color1": bgColor1,
		"color2": bgColor2,
	}
}
