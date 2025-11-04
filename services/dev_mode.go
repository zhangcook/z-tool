package services

import (
	"os"
	"path/filepath"
	"sync"
)

// DevModeService 开发者模式服务
type DevModeService struct {
	enabled bool
	mu      sync.RWMutex
}

var devModeService *DevModeService
var devModeOnce sync.Once

// GetDevModeService 获取开发者模式服务单例
func GetDevModeService() *DevModeService {
	devModeOnce.Do(func() {
		devModeService = &DevModeService{
			enabled: checkDevModeFile(),
		}
	})
	return devModeService
}

// checkDevModeFile 检查开发者模式文件是否存在
func checkDevModeFile() bool {
	// 获取可执行文件所在目录
	exePath, err := os.Executable()
	if err != nil {
		return false
	}
	exeDir := filepath.Dir(exePath)
	
	// 检查是否存在 dev_mode.flag 文件
	flagFile := filepath.Join(exeDir, "dev_mode.flag")
	if _, err := os.Stat(flagFile); err == nil {
		return true
	}
	
	// 检查是否存在 .dev 文件（隐藏文件）
	devFile := filepath.Join(exeDir, ".dev")
	if _, err := os.Stat(devFile); err == nil {
		return true
	}
	
	return false
}

// IsEnabled 检查开发者模式是否启用
func (s *DevModeService) IsEnabled() bool {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.enabled
}

// Enable 启用开发者模式
func (s *DevModeService) Enable() error {
	s.mu.Lock()
	defer s.mu.Unlock()
	
	// 获取可执行文件所在目录
	exePath, err := os.Executable()
	if err != nil {
		return err
	}
	exeDir := filepath.Dir(exePath)
	
	// 创建开发者模式标志文件
	flagFile := filepath.Join(exeDir, "dev_mode.flag")
	file, err := os.Create(flagFile)
	if err != nil {
		return err
	}
	file.Close()
	
	s.enabled = true
	return nil
}

// Disable 禁用开发者模式
func (s *DevModeService) Disable() error {
	s.mu.Lock()
	defer s.mu.Unlock()
	
	// 获取可执行文件所在目录
	exePath, err := os.Executable()
	if err != nil {
		return err
	}
	exeDir := filepath.Dir(exePath)
	
	// 删除开发者模式标志文件
	flagFile := filepath.Join(exeDir, "dev_mode.flag")
	os.Remove(flagFile)
	
	devFile := filepath.Join(exeDir, ".dev")
	os.Remove(devFile)
	
	s.enabled = false
	return nil
}

// Toggle 切换开发者模式
func (s *DevModeService) Toggle() error {
	if s.IsEnabled() {
		return s.Disable()
	}
	return s.Enable()
}

// Refresh 刷新开发者模式状态（重新检查文件）
func (s *DevModeService) Refresh() {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.enabled = checkDevModeFile()
}


