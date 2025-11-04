# z-TOOL 个人工具箱

<div align="center">

![Version](https://img.shields.io/badge/version-1.0.0-blue.svg)
![Go](https://img.shields.io/badge/Go-1.24.9-00ADD8?logo=go)
![Wails](https://img.shields.io/badge/Wails-2.10.2-0078D4?logo=wails)
![License](https://img.shields.io/badge/license-Proprietary-red.svg)

**一个基于 Wails + React 构建的跨平台桌面应用工具箱**

</div>

---

## 📋 目录

- [项目简介](#项目简介)
- [功能特性](#功能特性)
- [技术栈](#技术栈)
- [项目结构](#项目结构)
- [快速开始](#快速开始)
  - [环境要求](#环境要求)
  - [安装依赖](#安装依赖)
  - [配置说明](#配置说明)
  - [开发模式](#开发模式)
  - [构建应用](#构建应用)
- [安装程序打包](#安装程序打包)
- [功能说明](#功能说明)
  - [用户认证](#用户认证)
  - [IDE 管理](#ide-管理)
  - [版本管理](#版本管理)
  - [开发者模式](#开发者模式)
  - [配置中心](#配置中心)
- [数据库设计](#数据库设计)
- [API 文档](#api-文档)
- [故障排查](#故障排查)
- [开发指南](#开发指南)
- [许可证](#许可证)

---

## 🎯 项目简介

**z-TOOL** 是一个功能丰富的个人工具箱桌面应用，基于 **Wails v2** 框架开发，采用 **Go + React** 技术栈。该应用提供了用户认证、IDE 管理、版本管理、配置中心等核心功能，支持 Windows、macOS、Linux 等主流操作系统。

### 核心优势

- 🚀 **跨平台支持** - 基于 Wails 框架，一次开发，多平台运行
- 🎨 **现代化 UI** - 使用 Ant Design 组件库，界面美观易用
- 🔐 **安全可靠** - 支持用户认证、密码加密、会话管理
- 📦 **配置管理** - 集成 Nacos 配置中心，支持动态配置
- 🛠️ **IDE 管理** - 自动检测和管理 JetBrains IDE 许可证信息
- 🔄 **版本控制** - 内置版本管理和更新检查机制

---

## ✨ 功能特性

### 1. 用户认证系统
- ✅ 用户注册/登录
- ✅ 图片验证码验证
- ✅ 密码加密存储（bcrypt）
- ✅ 会话管理（Redis）
- ✅ 自动登录功能
- ✅ 记住密码功能
- ✅ 忘记密码功能

### 2. IDE 管理
- ✅ 自动扫描 JetBrains IDE 安装目录
- ✅ 解析 IDE 许可证信息
- ✅ 显示许可证详细信息（许可证ID、用户名称、产品列表等）
- ✅ 支持多种 JetBrains IDE（IntelliJ IDEA、GoLand、WebStorm 等）

### 3. 版本管理
- ✅ 版本检查与验证
- ✅ 更新提示
- ✅ 强制更新机制
- ✅ 版本状态管理（正常、已停用、过旧等）

### 4. 配置中心
- ✅ Nacos 配置中心集成
- ✅ 动态配置加载
- ✅ 配置热更新
- ✅ 本地配置缓存

### 5. 开发者模式
- ✅ 开发者模式开关
- ✅ 快捷键触发（Ctrl+Shift+D）
- ✅ 点击触发（5次点击标题）
- ✅ 绕过版本检查等限制

### 6. 其他功能
- ✅ 登录界面背景自定义（支持渐变、图片、视频）
- ✅ 自动刷新机制（验证码、背景配置）
- ✅ 响应式布局设计
- ✅ 多语言支持准备

---

## 🛠️ 技术栈

### 后端 (Go)
- **框架**: [Wails v2](https://wails.io/) - 跨平台桌面应用框架
- **Web 框架**: Wails 内置
- **ORM**: [GORM](https://gorm.io/) - Go 语言 ORM 框架
- **数据库**: 
  - MySQL - 主数据库
  - Redis - 缓存和会话存储
- **配置管理**: 
  - [Viper](https://github.com/spf13/viper) - 本地配置管理
  - [Nacos SDK](https://github.com/nacos-group/nacos-sdk-go) - 配置中心
- **验证码**: [base64Captcha](https://github.com/mojocn/base64Captcha) - 图片验证码生成
- **加密**: [golang.org/x/crypto](https://pkg.go.dev/golang.org/x/crypto) - bcrypt 密码加密

### 前端 (React)
- **框架**: React 18.2.0
- **UI 组件库**: [Ant Design](https://ant.design/) 5.28.0
- **路由**: React Router DOM 7.9.5
- **构建工具**: Vite 3.0.7
- **图标**: @ant-design/icons 6.1.0

### 开发工具
- **Go 版本**: 1.24.9
- **Node.js**: 建议使用 LTS 版本
- **打包工具**: NSIS (Windows 安装程序)

---

## 📁 项目结构

```
z-Tool/
├── app.go                      # 主应用逻辑，Wails 绑定
├── main.go                     # 程序入口
├── go.mod                      # Go 模块依赖
├── wails.json                  # Wails 项目配置
│
├── config/                     # 配置管理
│   ├── config.go               # 配置结构体和初始化
│   └── config.yaml             # 本地配置文件
│
├── database/                   # 数据库管理
│   ├── db.go                   # MySQL 和 Redis 连接
│   └── migrate.go              # 数据库迁移
│
├── models/                     # 数据模型
│   └── user.go                 # 用户相关模型
│
├── services/                   # 业务逻辑服务
│   ├── auth_service.go         # 用户认证服务
│   ├── captcha_service.go      # 验证码服务
│   ├── ide_service.go          # IDE 管理服务
│   ├── version_service.go      # 版本管理服务
│   ├── dev_mode.go             # 开发者模式服务
│   └── password_reset_service.go # 密码重置服务
│
├── frontend/                   # 前端代码
│   ├── src/
│   │   ├── App.jsx             # 主应用组件
│   │   ├── main.jsx            # 入口文件
│   │   ├── pages/              # 页面组件
│   │   │   ├── Login.jsx       # 登录/注册页面
│   │   │   ├── Dashboard.jsx   # 仪表板
│   │   │   ├── IDEManager.jsx  # IDE 管理页面
│   │   │   ├── UserProfile.jsx # 用户资料页面
│   │   │   └── ForgotPassword.jsx # 忘记密码页面
│   │   ├── components/         # 通用组件
│   │   │   ├── VersionGuard.jsx # 版本检查组件
│   │   │   └── IDELicenseModal.jsx # IDE 许可证弹窗
│   │   ├── hooks/              # React Hooks
│   │   │   └── useVersionCheck.js # 版本检查 Hook
│   │   └── utils/              # 工具函数
│   │       └── machineCode.js  # 机器码生成
│   ├── package.json            # 前端依赖
│   └── vite.config.js          # Vite 配置
│
├── build/                      # 构建输出
│   ├── bin/                    # 编译后的可执行文件
│   └── windows/                # Windows 平台相关
│       └── installer/          # NSIS 安装程序脚本
│
├── cache/                      # 缓存目录
│   └── nacos/                  # Nacos 配置缓存
│
└── logs/                       # 日志目录
    └── nacos/                  # Nacos 日志
```

---

## 🚀 快速开始

### 环境要求

#### 必需环境
- **Go**: 1.24.0 或更高版本
- **Node.js**: 16.x 或更高版本（建议使用 LTS 版本）
- **npm**: 8.x 或更高版本

#### 可选依赖
- **MySQL**: 5.7+ 或 8.0+（用于数据存储）
- **Redis**: 6.0+（用于缓存和会话管理）
- **Nacos**: 2.0+（用于配置中心，可选）

#### 平台特定工具
- **Windows**: 
  - NSIS 3.0+（用于创建安装程序）
  - WebView2（Wails 会自动处理）

### 安装依赖

#### 1. 安装 Wails CLI

```bash
go install github.com/wailsapp/wails/v2/cmd/wails@latest
```

#### 2. 安装前端依赖

```bash
cd frontend
npm install
cd ..
```

#### 3. 安装 Go 依赖

```bash
go mod download
```

### 配置说明

#### 1. 配置文件位置

应用会按以下优先级查找配置文件：

1. `{可执行文件目录}/config/config.yaml`
2. `{可执行文件目录}/config.yaml`
3. `./config/config.yaml`
4. `./config.yaml`

#### 2. 配置文件格式

**首次使用**：复制配置模板文件：

```bash
cp config/config.yaml.example config/config.yaml
```

然后编辑 `config/config.yaml`，填入你的实际配置信息：

```yaml
# Nacos 配置中心连接信息
nacos:
  server_addr: "localhost:8848"              # Nacos 服务器地址
  namespace_id: "your-namespace-id"          # 命名空间 ID
  data_id: "z-tool"                          # 配置 Data ID
  group: "DEFAULT_GROUP"                     # 配置分组
  username: "nacos"                          # 用户名
  password: "your-password"                   # 密码
  timeout_ms: 5000                           # 超时时间（毫秒）
  log_dir: "./logs/nacos"                    # 日志目录
  cache_dir: "./cache/nacos"                 # 缓存目录
  log_level: "info"                          # 日志级别
```

**重要提示**：
- ⚠️ **不要将 `config/config.yaml` 提交到版本控制系统**
- ✅ 配置文件已添加到 `.gitignore`，不会被提交
- ✅ 使用 `config.yaml.example` 作为模板

#### 3. Nacos 配置内容

在 Nacos 配置中心中，`data_id: z-tool` 的配置内容应为 JSON 格式：

```json
{
  "mysql": {
    "host": "your-mysql-host",
    "pass": "your-mysql-password",
    "post": 3306,
    "data": "your-database-name"
  },
  "redis": {
    "host": "your-redis-host",
    "pass": "your-redis-password",
    "post": 6379
  }
}
```

**注意**: 
- 请将示例中的占位符替换为你的实际配置信息
- 如果未配置 Nacos，应用会以受限模式运行（数据库功能不可用）

### 开发模式

#### 启动开发服务器

```bash
wails dev
```

这将：
1. 启动 Vite 开发服务器（前端热重载）
2. 启动 Go 后端服务
3. 自动打开应用窗口

#### 浏览器开发模式

开发服务器也会在 `http://localhost:34115` 上运行，你可以在浏览器中访问并调用 Go 方法进行调试。

### 构建应用

#### 开发构建

```bash
wails build
```

#### 生产构建（优化）

```bash
wails build -clean
```

#### 特定平台构建

```bash
# Windows
wails build -platform windows/amd64

# macOS
wails build -platform darwin/amd64

# Linux
wails build -platform linux/amd64
```

---

## 📦 安装程序打包

### Windows NSIS 安装程序

#### 1. 安装 NSIS

下载并安装 [NSIS](https://nsis.sourceforge.io/Download) (3.0 或更高版本)

#### 2. 构建应用

```bash
wails build -platform windows/amd64 --nsis
```

#### 3. 生成安装程序

构建完成后，安装程序将位于：
```
build/bin/z-TOOL-amd64-installer.exe
```

#### 4. 安装程序特性

- ✅ 自动创建必要的目录结构（config、logs、cache）
- ✅ 创建桌面快捷方式
- ✅ 创建开始菜单快捷方式
- ✅ 注册表卸载信息
- ✅ 多语言支持（英文、简体中文）
- ✅ 自动安装 WebView2（如果需要）

### 手动打包（高级）

如果需要自定义安装程序，可以编辑 `build/windows/installer/project.nsi`，然后使用 NSIS 编译器：

```bash
makensis build/windows/installer/project.nsi
```

---

## 📚 功能说明

### 用户认证

#### 注册新用户

1. 在登录页面点击"注册"标签
2. 填写用户名、邮箱、手机号、密码
3. 输入验证码
4. 点击"注册"按钮

#### 登录

1. 在登录页面输入用户名和密码
2. 输入验证码
3. （可选）勾选"记住密码"
4. 点击"登录"按钮

#### 自动登录

如果勾选了"记住密码"，下次打开应用时会自动登录。

#### 忘记密码

1. 点击"忘记密码"链接
2. 输入用户名或邮箱
3. 按照提示完成密码重置

### IDE 管理

#### 功能特性

- **自动扫描**: 应用会自动扫描系统中安装的 JetBrains IDE
- **许可证解析**: 自动解析 IDE 许可证文件（`.key` 文件）
- **详细信息**: 显示许可证 ID、用户名称、许可证类型、产品列表等

#### 支持的 IDE

- IntelliJ IDEA
- GoLand
- WebStorm
- PyCharm
- PhpStorm
- CLion
- Rider
- 其他 JetBrains IDE

#### 使用步骤

1. 登录后进入仪表板
2. 点击左侧菜单的"IDE 管理"
3. 查看已安装的 IDE 列表
4. 点击 IDE 项查看许可证详细信息

### 版本管理

#### 版本检查

应用启动时会自动检查版本状态：

- **正常**: 版本可用，可以正常使用
- **已停用**: 当前版本已停用，建议更新
- **过旧**: 当前版本过旧，建议更新
- **强制更新**: 必须更新后才能继续使用

#### 版本状态

版本信息存储在数据库中，包括：

- 版本号（version）
- 版本代码（version_code）
- 状态（status）
- 是否强制更新（force_update）
- 更新提示信息（update_message）
- 登录界面背景配置

### 开发者模式

#### 启用方式

有两种方式可以启用开发者模式：

1. **快捷键**: 按 `Ctrl + Shift + D`
2. **点击触发**: 在登录页面连续点击标题 5 次

#### 功能

启用开发者模式后：

- 绕过版本检查
- 允许在没有数据库的情况下运行
- 显示调试信息

#### 查看状态

在仪表板右上角可以查看开发者模式状态，并可以手动切换。

### 配置中心

#### Nacos 集成

应用集成了 Nacos 配置中心，支持：

- **动态配置**: 从 Nacos 读取 MySQL 和 Redis 配置
- **配置热更新**: 配置变更时自动更新
- **本地缓存**: 配置缓存到本地，离线时使用缓存

#### 配置测试

在仪表板的"配置中心"部分，可以：

1. 查看当前配置信息
2. 测试 Nacos 连接
3. 查看配置详情

---

## 🗄️ 数据库设计

### 主要数据表

#### users - 用户表

| 字段 | 类型 | 说明 |
|------|------|------|
| id | bigint | 主键，自增 |
| username | varchar(50) | 用户名，唯一 |
| email | varchar(100) | 邮箱，唯一 |
| phone | varchar(20) | 手机号，唯一 |
| password_hash | varchar(255) | 密码哈希（bcrypt） |
| created_at | datetime | 创建时间 |
| updated_at | datetime | 更新时间 |

#### login_logs - 登录日志表

| 字段 | 类型 | 说明 |
|------|------|------|
| id | bigint | 主键，自增 |
| user_id | bigint | 用户 ID |
| ip_address | varchar(45) | IP 地址 |
| user_agent | text | 用户代理 |
| login_at | datetime | 登录时间 |
| success | tinyint(1) | 是否成功 |

#### versions - 版本表

| 字段 | 类型 | 说明 |
|------|------|------|
| id | bigint | 主键，自增 |
| version | varchar(20) | 版本号 |
| version_code | int | 版本代码 |
| status | varchar(20) | 状态（normal/deprecated/old） |
| force_update | tinyint(1) | 是否强制更新 |
| update_message | text | 更新提示信息 |
| login_bg_type | varchar(20) | 登录背景类型 |
| login_bg_url | varchar(255) | 登录背景 URL |
| login_bg_color1 | varchar(20) | 登录背景颜色1 |
| login_bg_color2 | varchar(20) | 登录背景颜色2 |
| created_at | datetime | 创建时间 |
| updated_at | datetime | 更新时间 |

### 数据库迁移

应用启动时会自动执行数据库迁移，创建所有必要的表结构。

如果需要手动执行迁移，可以查看 `database/migrate.go` 文件。

---

## 📖 API 文档

### 用户认证 API

#### Register - 用户注册

```go
Register(req *models.UserRegisterRequest) (*models.User, error)
```

**请求参数**:
- `username` (string): 用户名
- `email` (string): 邮箱
- `phone` (string): 手机号
- `password` (string): 密码
- `captcha_id` (string): 验证码 ID
- `captcha` (string): 验证码答案

**返回**: 注册成功的用户信息

#### Login - 用户登录

```go
Login(req *models.UserLoginRequest) (*models.UserResponse, error)
```

**请求参数**:
- `username` (string): 用户名
- `password` (string): 密码
- `captcha_id` (string): 验证码 ID
- `captcha` (string): 验证码答案
- `remember_me` (bool): 是否记住密码

**返回**: 用户信息和会话 ID

#### Logout - 退出登录

```go
Logout(sessionId string) error
```

**请求参数**:
- `sessionId` (string): 会话 ID

### 验证码 API

#### GetCaptcha - 获取验证码

```go
GetCaptcha() (map[string]interface{}, error)
```

**返回**:
- `id` (string): 验证码 ID
- `base64` (string): 验证码图片（Base64）

### IDE 管理 API

#### GetIDEList - 获取 IDE 列表

```go
GetIDEList() (map[string]interface{}, error)
```

**返回**: IDE 列表，包含路径和许可证文件信息

#### GetIDELicense - 获取 IDE 许可证信息

```go
GetIDELicense(keyPath string) (map[string]interface{}, error)
```

**请求参数**:
- `keyPath` (string): 许可证文件路径

**返回**: 许可证详细信息

### 版本管理 API

#### ValidateVersion - 验证版本

```go
ValidateVersion() (map[string]interface{}, error)
```

**返回**:
- `valid` (bool): 是否有效
- `status` (string): 版本状态
- `message` (string): 提示信息
- `update_available` (bool): 是否有更新

#### GetLoginBackground - 获取登录背景配置

```go
GetLoginBackground() (map[string]interface{}, error)
```

**返回**:
- `type` (string): 背景类型（gradient/image/video）
- `url` (string): 背景 URL（如果是图片或视频）
- `color1` (string): 渐变颜色1（如果是渐变）
- `color2` (string): 渐变颜色2（如果是渐变）

### 开发者模式 API

#### GetDevMode - 获取开发者模式状态

```go
GetDevMode() (bool, error)
```

**返回**: 是否启用开发者模式

#### ToggleDevMode - 切换开发者模式

```go
ToggleDevMode() (bool, error)
```

**返回**: 切换后的状态

---

## 🔧 故障排查

### 常见问题

#### 1. 配置文件找不到

**症状**: 启动时提示 "未找到配置文件"

**解决方案**:
1. 确保 `config/config.yaml` 文件存在
2. 检查配置文件路径是否正确
3. 应用会自动创建默认配置文件（如果可能）

#### 2. 数据库连接失败

**症状**: 启动时提示 "数据库连接失败"

**解决方案**:
1. 检查 MySQL 服务是否运行
2. 检查配置文件中的数据库连接信息
3. 确保数据库用户有足够的权限
4. 检查网络连接

#### 3. Redis 连接失败

**症状**: 启动时提示 "Redis 连接失败"

**解决方案**:
1. 检查 Redis 服务是否运行
2. 检查配置文件中的 Redis 连接信息
3. 检查 Redis 密码是否正确
4. 检查网络连接

#### 4. Nacos 连接失败

**症状**: 启动时提示 "Nacos 连接失败"

**解决方案**:
1. 检查 Nacos 服务是否运行
2. 检查配置文件中的 Nacos 连接信息
3. 检查网络连接
4. 注意：Nacos 连接失败不会影响应用启动，但配置中心功能不可用

#### 5. 版本检查一直加载

**症状**: 打开应用后一直显示 "正在检查版本..."

**解决方案**:
1. 检查数据库连接是否正常
2. 检查版本表中是否有数据
3. 启用开发者模式绕过版本检查
4. 查看控制台日志获取详细错误信息

#### 6. 背景不自动刷新

**症状**: 登录页面背景不自动更新

**解决方案**:
1. 检查数据库中的版本配置
2. 查看浏览器控制台日志
3. 手动刷新验证码和背景（应用会自动刷新）

#### 7. IDE 许可证解析失败

**症状**: IDE 管理页面显示许可证解析错误

**解决方案**:
1. 检查许可证文件是否存在
2. 检查许可证文件格式是否正确
3. 查看控制台日志获取详细错误信息

### 日志查看

应用日志位于以下位置：

- **Nacos 日志**: `logs/nacos/nacos-sdk.log`
- **应用日志**: 控制台输出（开发模式）或系统日志（生产模式）

### 开发者模式

如果遇到问题，可以启用开发者模式：

1. 在登录页面按 `Ctrl + Shift + D`，或
2. 连续点击标题 5 次

开发者模式可以绕过某些检查，方便调试。

---

## 💻 开发指南

### 添加新的服务

1. 在 `services/` 目录下创建新的服务文件
2. 实现服务接口
3. 在 `app.go` 中注册服务
4. 在 `app.go` 中添加 Wails 绑定方法

示例：

```go
// services/my_service.go
package services

type MyService struct{}

func NewMyService() *MyService {
    return &MyService{}
}

func (s *MyService) DoSomething() error {
    // 实现逻辑
    return nil
}
```

```go
// app.go
func (a *App) MyMethod() error {
    return a.myService.DoSomething()
}
```

### 添加新的前端页面

1. 在 `frontend/src/pages/` 目录下创建新的页面组件
2. 在 `App.jsx` 中添加路由
3. 在 `Dashboard.jsx` 中添加菜单项

### 数据库迁移

编辑 `database/migrate.go` 文件，添加新的模型：

```go
func AutoMigrate() error {
    // ... 现有迁移
    
    // 添加新表
    err = DB.AutoMigrate(&models.MyModel{})
    if err != nil {
        return err
    }
    
    return nil
}
```

### 前端样式

应用使用 Ant Design 组件库，也支持自定义 CSS。

- 全局样式: `frontend/src/style.css`
- 组件样式: 各组件目录下的 `.css` 文件

---

## 📝 更新日志

### v1.0.0 (2025-01-XX)

- ✨ 初始版本发布
- ✅ 用户认证系统（注册/登录/忘记密码）
- ✅ 图片验证码功能
- ✅ IDE 管理功能
- ✅ 版本管理系统
- ✅ Nacos 配置中心集成
- ✅ 开发者模式
- ✅ NSIS 安装程序打包
- ✅ 登录界面背景自定义
- ✅ 自动刷新机制

---

## 📄 许可证

本项目采用开源许可证，详见 [LICENSE](LICENSE) 文件。

---

## 👥 贡献者

感谢所有为本项目做出贡献的开发者！

---

## 📮 联系方式

如有问题或建议，请通过以下方式联系：

- **Issues**: 在 GitHub 上提交 Issue
- **Pull Requests**: 欢迎提交 PR 贡献代码

---

## 🙏 致谢

感谢以下开源项目：

- [Wails](https://wails.io/) - 跨平台桌面应用框架
- [React](https://react.dev/) - UI 框架
- [Ant Design](https://ant.design/) - UI 组件库
- [GORM](https://gorm.io/) - Go ORM 框架
- [Nacos](https://nacos.io/) - 配置中心
- [base64Captcha](https://github.com/mojocn/base64Captcha) - 验证码生成库

---

<div align="center">

**Made with ❤️ by z-TOOL Contributors**

</div>
