package services

import (
	"encoding/base64"
	"encoding/json"
	"encoding/xml"
	"fmt"
	"io/ioutil"
	"os"
	"path/filepath"
	"strings"
	"unicode/utf16"

	"github.com/google/uuid"
)

type IDEService struct{}

func NewIDEService() *IDEService {
	return &IDEService{}
}

// LicenseKey 许可证密钥结构
type LicenseKey struct {
	XMLName       xml.Name  `xml:"certificate-key" json:"-"`
	LicenseID     string    `xml:"license-id" json:"license_id"`
	LicenseeName  string    `xml:"licensee-name" json:"licensee_name"`
	LicenseeType  string    `xml:"licensee-type" json:"licensee_type"`
	Restriction   string    `xml:"restriction" json:"restriction"`
	Products      []Product `xml:"products>product" json:"products"`
	Metadata      string    `xml:"metadata" json:"metadata"`
	Hash          string    `xml:"hash" json:"hash"`
	GracePeriod   int       `xml:"grace-period-days" json:"grace_period_days"`
	AutoProlong   bool      `xml:"auto-prolongated" json:"auto_prolongated"`
	IsAutoProlong bool      `xml:"is-auto-prolongated" json:"is_auto_prolongated"`
	Trial         bool      `xml:"trial" json:"trial"`
	AIAllowed     bool      `xml:"ai-allowed" json:"ai_allowed"`
	Signature     string    `xml:"signature" json:"signature"`
}

// licenseKeyJSON 临时结构体，用于解析 JetBrains 许可证 JSON（驼峰命名）
type licenseKeyJSON struct {
	LicenseID     string        `json:"licenseId"`
	LicenseeName  string        `json:"licenseeName"`
	LicenseeType  string        `json:"licenseeType"`
	Restriction   string        `json:"licenseRestriction"`
	Products      []productJSON `json:"products"`
	Metadata      string        `json:"metadata"`
	Hash          string        `json:"hash"`
	GracePeriod   int           `json:"gracePeriodDays"`
	AutoProlong   bool          `json:"autoProlongated"`
	IsAutoProlong bool          `json:"isAutoProlongated"`
	Trial         bool          `json:"trial"`
	AIAllowed     bool          `json:"aiAllowed"`
	Signature     string        `json:"signature"`
}

type productJSON struct {
	Code         string `json:"code"`
	PaidUpTo     string `json:"paidUpTo"`
	Extended     bool   `json:"extended"`
	FallbackDate string `json:"fallbackDate"`
}

// Product 产品信息结构
type Product struct {
	Code         string `xml:"code" json:"code"`
	PaidUpTo     string `xml:"paid-up-to" json:"paid_up_to"`
	Extended     bool   `xml:"extended" json:"extended"`
	FallbackDate string `xml:"fallback-date" json:"fallback_date"`
}

// IDEInfo IDE信息结构
type IDEInfo struct {
	Name    string `json:"name"`
	Path    string `json:"path"`
	Version string `json:"version"`
}

// GetIDEList 获取已安装的 JetBrains IDE 列表
func (s *IDEService) GetIDEList() ([]IDEInfo, error) {
	roamingDir, err := os.UserConfigDir()
	if err != nil {
		return nil, fmt.Errorf("无法获取AppData目录: %w", err)
	}

	jetbrainsDir := filepath.Join(roamingDir, "JetBrains")

	// 检查目录是否存在
	if _, err := os.Stat(jetbrainsDir); os.IsNotExist(err) {
		return []IDEInfo{}, nil // 目录不存在，返回空列表
	}

	entries, err := os.ReadDir(jetbrainsDir)
	if err != nil {
		return nil, fmt.Errorf("读取JetBrains目录失败: %w", err)
	}

	var ideList []IDEInfo
	products := []string{"IntelliJIdea", "PyCharm", "WebStorm", "GoLand", "PhpStorm", "CLion", "RubyMine", "Rider", "DataGrip", "AndroidStudio", "RustRover"}

	for _, entry := range entries {
		if entry.IsDir() {
			dirName := entry.Name()
			// 跳过非IDE目录
			if dirName == "consentOptions" || dirName == "PermanentUserId" {
				continue
			}

			for _, product := range products {
				if len(dirName) >= len(product) && strings.HasPrefix(dirName, product) {
					fullPath := filepath.Join(jetbrainsDir, dirName)
					version := strings.TrimPrefix(dirName, product)

					ideList = append(ideList, IDEInfo{
						Name:    product,
						Path:    fullPath,
						Version: version,
					})
					break
				}
			}
		}
	}

	return ideList, nil
}

// GetIDELicense 获取IDE的许可证信息
func (s *IDEService) GetIDELicense(idePath string) (*LicenseKey, error) {
	// 尝试在多个可能的子目录中查找 .key 文件
	searchPaths := []string{
		idePath,
		filepath.Join(idePath, "options"),
		filepath.Join(idePath, "config", "options"),
	}

	var keyFile string
	for _, searchPath := range searchPaths {
		if _, err := os.Stat(searchPath); os.IsNotExist(err) {
			continue
		}

		files, err := os.ReadDir(searchPath)
		if err != nil {
			continue
		}

		for _, file := range files {
			if !file.IsDir() && filepath.Ext(file.Name()) == ".key" {
				keyFile = filepath.Join(searchPath, file.Name())
				break
			}
		}

		if keyFile != "" {
			break
		}
	}

	if keyFile == "" {
		// 返回一个空的许可证对象，而不是错误
		return &LicenseKey{
			LicenseID:    "未找到许可证文件",
			LicenseeName: "请先激活IDE",
			LicenseeType: "-",
			Trial:        true,
			Products:     []Product{},
		}, nil
	}

	license, err := s.parseLicenseFile(keyFile)
	if err != nil {
		// 解析失败时也返回默认信息
		return &LicenseKey{
			LicenseID:    "解析失败",
			LicenseeName: fmt.Sprintf("错误: %v", err),
			LicenseeType: "-",
			Trial:        true,
			Products:     []Product{},
		}, nil
	}

	return license, nil
}

// ResetIDEMachineCode 重置IDE机器码（PermanentUserId）
func (s *IDEService) ResetIDEMachineCode() (string, error) {
	roamingDir, err := os.UserConfigDir()
	if err != nil {
		return "", fmt.Errorf("无法获取AppData目录: %w", err)
	}

	jetbrainsDir := filepath.Join(roamingDir, "JetBrains")
	permanentUserIdPath := filepath.Join(jetbrainsDir, "PermanentUserId")

	// 读取旧的ID
	oldID, _ := ioutil.ReadFile(permanentUserIdPath)

	// 生成新的UUID
	newUUID := uuid.New().String()

	// 写入新的UUID
	err = ioutil.WriteFile(permanentUserIdPath, []byte(newUUID), 0644)
	if err != nil {
		return "", fmt.Errorf("写入PermanentUserId失败: %w", err)
	}

	return fmt.Sprintf("旧ID: %s\n新ID: %s", string(oldID), newUUID), nil
}

// SaveActivationToken 保存激活token
func (s *IDEService) SaveActivationToken(token string) error {
	roamingDir, err := os.UserConfigDir()
	if err != nil {
		return fmt.Errorf("无法获取AppData目录: %w", err)
	}

	jetbrainsDir := filepath.Join(roamingDir, "JetBrains")
	tokenFile := filepath.Join(jetbrainsDir, "token.json")

	// 确保目录存在
	if err := os.MkdirAll(jetbrainsDir, 0755); err != nil {
		return fmt.Errorf("创建目录失败: %w", err)
	}

	// 创建token数据
	tokenData := map[string]string{
		"access_token": token,
	}

	// 写入JSON文件
	jsonData, err := json.MarshalIndent(tokenData, "", "  ")
	if err != nil {
		return fmt.Errorf("JSON序列化失败: %w", err)
	}

	err = ioutil.WriteFile(tokenFile, jsonData, 0644)
	if err != nil {
		return fmt.Errorf("写入文件失败: %w", err)
	}

	return nil
}

// DeleteActivationToken 删除激活token
func (s *IDEService) DeleteActivationToken() error {
	roamingDir, err := os.UserConfigDir()
	if err != nil {
		return fmt.Errorf("无法获取AppData目录: %w", err)
	}

	tokenFile := filepath.Join(roamingDir, "JetBrains", "token.json")

	// 检查文件是否存在
	if _, err := os.Stat(tokenFile); os.IsNotExist(err) {
		return nil // 文件不存在，视为成功
	}

	// 解除只读属性
	_ = os.Chmod(tokenFile, 0666)

	// 删除文件
	err = os.Remove(tokenFile)
	if err != nil {
		return fmt.Errorf("删除文件失败: %w", err)
	}

	return nil
}

// ReadActivationToken 读取激活token
func (s *IDEService) ReadActivationToken() (string, error) {
	roamingDir, err := os.UserConfigDir()
	if err != nil {
		return "", fmt.Errorf("无法获取AppData目录: %w", err)
	}

	tokenFile := filepath.Join(roamingDir, "JetBrains", "token.json")

	data, err := ioutil.ReadFile(tokenFile)
	if err != nil {
		return "", fmt.Errorf("读取文件失败: %w", err)
	}

	var tokenData map[string]string
	err = json.Unmarshal(data, &tokenData)
	if err != nil {
		return "", fmt.Errorf("JSON解析失败: %w", err)
	}

	return tokenData["access_token"], nil
}

// parseLicenseFile 解析许可证文件
func (s *IDEService) parseLicenseFile(keyFile string) (*LicenseKey, error) {
	data, err := os.ReadFile(keyFile)
	if err != nil {
		return nil, fmt.Errorf("读取文件失败: %w", err)
	}

	var licenseText string

	// 检查是否是UTF-16LE编码（检查null字节）
	// UTF-16LE的特征：每个ASCII字符后跟一个0x00字节
	isUTF16 := false
	if len(data) > 10 {
		// 检查前10个字节，如果有交替的0x00，可能是UTF-16LE
		nullCount := 0
		for i := 1; i < 10; i += 2 {
			if data[i] == 0x00 {
				nullCount++
			}
		}
		if nullCount >= 3 {
			isUTF16 = true
		}
	}

	// 也检查BOM标记
	if len(data) > 2 && data[0] == 0xFF && data[1] == 0xFE {
		isUTF16 = true
		data = data[2:] // 移除BOM
	}

	if isUTF16 {
		// UTF-16LE转UTF-8
		utf8Data, err := s.decodeUTF16LE(data)
		if err != nil {
			return nil, fmt.Errorf("UTF-16转换失败: %w", err)
		}
		licenseText = string(utf8Data)
	} else {
		// 直接按UTF-8读取
		licenseText = string(data)
	}

	// 清理许可证文本
	licenseText = strings.TrimSpace(licenseText)

	// 如果包含XML标签，提取标签内容
	if strings.Contains(licenseText, "<certificate-key>") || strings.Contains(licenseText, "certificate-key") {
		// 使用正则或简单字符串提取
		// 找到 <certificate-key> 或 certificate-key> 后的内容
		startTag := "<certificate-key>"
		endTag := "</certificate-key>"

		start := strings.Index(licenseText, startTag)
		if start == -1 {
			// 尝试查找没有 < 的版本
			start = strings.Index(licenseText, "certificate-key>")
			if start != -1 {
				start += len("certificate-key>")
			}
		} else {
			start += len(startTag)
		}

		end := strings.Index(licenseText, endTag)

		if start != -1 && end != -1 && end > start {
			licenseText = licenseText[start:end]
			licenseText = strings.TrimSpace(licenseText)
		} else if start != -1 && end == -1 {
			// 没有结束标签，取从开始标签到文件末尾，但移除可能的许可证信息文本
			licenseText = licenseText[start:]
			// 尝试找到许可证数据结束的地方（通常是"许可证信息"这样的文本）
			if idx := strings.Index(licenseText, "许可证信息"); idx != -1 {
				licenseText = licenseText[:idx]
			}
			licenseText = strings.TrimSpace(licenseText)
		}
	}

	// 移除所有换行符和多余空白
	licenseText = strings.ReplaceAll(licenseText, "\n", "")
	licenseText = strings.ReplaceAll(licenseText, "\r", "")
	licenseText = strings.ReplaceAll(licenseText, "\t", "")

	// 清理可能残留的XML标签片段
	licenseText = strings.ReplaceAll(licenseText, "key>", "")
	licenseText = strings.ReplaceAll(licenseText, "<key", "")
	licenseText = strings.ReplaceAll(licenseText, ">", "")
	licenseText = strings.ReplaceAll(licenseText, "<", "")

	// 移除多余空格，但保留单个空格
	licenseText = strings.Join(strings.Fields(licenseText), "")
	licenseText = strings.TrimSpace(licenseText)

	// 如果文本为空或太短
	if len(licenseText) < 10 {
		return nil, fmt.Errorf("许可证文件内容无效或为空")
	}

	// 检查是否包含 "-"，如果不包含可能是新格式
	if !strings.Contains(licenseText, "-") {
		// 直接尝试Base64解码
		return s.tryDirectDecode(licenseText)
	}

	// 许可证格式：LicenseID-Base64Data-Signature
	// 分割许可证数据（格式：part1-part2-part3）
	parts := strings.SplitN(licenseText, "-", 3)
	if len(parts) < 2 {
		return nil, fmt.Errorf("许可证格式无效：需要至少2部分，当前: %d 部分", len(parts))
	}

	// parts[0] = 许可证ID (如: PNY39TGOMSDCBMQ)
	// parts[1] = Base64编码的许可证JSON数据
	// parts[2] = 签名（可选）

	// 对 Base64 部分也进行清理（移除可能的空格和换行）
	base64Part := parts[1]
	base64Part = strings.ReplaceAll(base64Part, " ", "")
	base64Part = strings.ReplaceAll(base64Part, "\n", "")
	base64Part = strings.ReplaceAll(base64Part, "\r", "")
	base64Part = strings.ReplaceAll(base64Part, "\t", "")

	// Base64解码第二部分（许可证数据）
	return s.tryDirectDecode(base64Part)
}

// tryDirectDecode 尝试直接解码Base64数据
func (s *IDEService) tryDirectDecode(encodedData string) (*LicenseKey, error) {
	var jsonData []byte
	var decodeErr error

	// 清理可能的空白字符
	encodedData = strings.TrimSpace(encodedData)

	// 尝试多种Base64解码方式
	jsonData, decodeErr = base64.RawURLEncoding.DecodeString(encodedData)
	if decodeErr != nil {
		jsonData, decodeErr = base64.StdEncoding.DecodeString(encodedData)
		if decodeErr != nil {
			// 尝试URL编码
			jsonData, decodeErr = base64.URLEncoding.DecodeString(encodedData)
			if decodeErr != nil {
				// 尝试去除填充
				cleanPart := strings.TrimRight(encodedData, "=")
				jsonData, decodeErr = base64.RawURLEncoding.DecodeString(cleanPart)
				if decodeErr != nil {
					return nil, fmt.Errorf("Base64解码失败: %w (input: %s)", decodeErr, encodedData[:min(50, len(encodedData))])
				}
			}
		}
	}

	// 检查解码后的数据是否看起来像 JSON
	jsonStr := string(jsonData)
	if !strings.HasPrefix(strings.TrimSpace(jsonStr), "{") {
		// 可能是 XML 或其他格式，尝试查找 JSON 部分
		if strings.Contains(jsonStr, "{") {
			start := strings.Index(jsonStr, "{")
			end := strings.LastIndex(jsonStr, "}")
			if start != -1 && end != -1 && end > start {
				jsonStr = jsonStr[start : end+1]
				jsonData = []byte(jsonStr)
			}
		} else {
			return nil, fmt.Errorf("解码后的数据不是有效的 JSON 格式，前100个字节: %s", jsonStr[:min(100, len(jsonStr))])
		}
	}

	// 尝试解析为驼峰命名的 JSON（JetBrains 格式）
	var tempLicense licenseKeyJSON
	if err := json.Unmarshal(jsonData, &tempLicense); err == nil {
		// 转换为我们标准的结构体
		license := LicenseKey{
			LicenseID:     tempLicense.LicenseID,
			LicenseeName:  tempLicense.LicenseeName,
			LicenseeType:  tempLicense.LicenseeType,
			Restriction:   tempLicense.Restriction,
			Metadata:      tempLicense.Metadata,
			Hash:          tempLicense.Hash,
			GracePeriod:   tempLicense.GracePeriod,
			AutoProlong:   tempLicense.AutoProlong,
			IsAutoProlong: tempLicense.IsAutoProlong,
			Trial:         tempLicense.Trial,
			AIAllowed:     tempLicense.AIAllowed,
			Signature:     tempLicense.Signature,
		}
		// 转换产品信息
		for _, p := range tempLicense.Products {
			license.Products = append(license.Products, Product{
				Code:         p.Code,
				PaidUpTo:     p.PaidUpTo,
				Extended:     p.Extended,
				FallbackDate: p.FallbackDate,
			})
		}
		return &license, nil
	}

	// 如果驼峰命名失败，尝试下划线命名（标准格式）
	var license LicenseKey
	if err := json.Unmarshal(jsonData, &license); err != nil {
		return nil, fmt.Errorf("JSON解析失败: %w (解码后数据前200字节: %s)", err, string(jsonData[:min(200, len(jsonData))]))
	}

	return &license, nil
}

// min 辅助函数
func min(a, b int) int {
	if a < b {
		return a
	}
	return b
}

// decodeUTF16LE UTF-16LE 转 UTF-8
func (s *IDEService) decodeUTF16LE(b []byte) ([]byte, error) {
	if len(b)%2 != 0 {
		b = b[:len(b)-1]
	}

	u16s := make([]uint16, len(b)/2)
	for i := 0; i < len(u16s); i++ {
		u16s[i] = uint16(b[2*i]) | uint16(b[2*i+1])<<8
	}

	runes := utf16.Decode(u16s)
	return []byte(string(runes)), nil
}
