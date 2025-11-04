# 贡献指南

感谢你对 z-TOOL 项目的兴趣！我们欢迎所有形式的贡献。

## 如何贡献

### 报告 Bug

如果你发现了 Bug，请：

1. 检查 [Issues](https://github.com/your-username/z-Tool/issues) 中是否已经有相关报告
2. 如果没有，创建一个新的 Issue
3. 在 Issue 中详细描述：
   - Bug 的表现
   - 复现步骤
   - 预期行为
   - 实际行为
   - 环境信息（操作系统、Go 版本、Node.js 版本等）

### 提出新功能

如果你有新的功能想法：

1. 检查 [Issues](https://github.com/your-username/z-Tool/issues) 中是否已有相关讨论
2. 如果没有，创建一个新的 Issue，标签为 "enhancement"
3. 详细描述：
   - 功能需求
   - 使用场景
   - 可能的实现方案

### 提交代码

#### 1. Fork 项目

在 GitHub 上 Fork 本项目到你自己的账户。

#### 2. 克隆你的 Fork

```bash
git clone https://github.com/your-username/z-Tool.git
cd z-Tool
```

#### 3. 添加上游仓库

```bash
git remote add upstream https://github.com/original-owner/z-Tool.git
```

#### 4. 创建功能分支

```bash
git checkout -b feature/your-feature-name
# 或
git checkout -b fix/your-bug-fix
```

#### 5. 进行开发

- 编写代码
- 添加必要的测试
- 更新文档
- 确保代码遵循项目规范

#### 6. 提交更改

```bash
git add .
git commit -m "feat: add new feature"
# 或
git commit -m "fix: fix bug description"
```

**提交信息规范**：
- `feat:` - 新功能
- `fix:` - Bug 修复
- `docs:` - 文档更新
- `style:` - 代码格式调整（不影响功能）
- `refactor:` - 代码重构
- `test:` - 测试相关
- `chore:` - 构建过程或辅助工具的变动

#### 7. 同步上游更改

在提交 PR 之前，确保你的分支是最新的：

```bash
git fetch upstream
git checkout main
git merge upstream/main
git checkout your-feature-branch
git rebase main
```

#### 8. 推送更改

```bash
git push origin your-feature-branch
```

#### 9. 创建 Pull Request

1. 在 GitHub 上创建 Pull Request
2. 详细描述你的更改
3. 关联相关的 Issue（如果有）
4. 等待代码审查

## 代码规范

### Go 代码规范

- 遵循 Go 官方代码规范
- 使用 `gofmt` 格式化代码
- 使用有意义的变量和函数名
- 添加必要的注释

```bash
# 格式化代码
go fmt ./...

# 运行静态分析
go vet ./...
```

### JavaScript/React 代码规范

- 遵循 ESLint 规则
- 使用 Prettier 格式化代码
- 保持组件简洁和可复用

```bash
# 检查代码
npm run lint

# 格式化代码
npm run format
```

### 提交前检查清单

- [ ] 代码已格式化
- [ ] 所有测试通过
- [ ] 没有引入新的警告或错误
- [ ] 更新了相关文档
- [ ] 提交信息符合规范
- [ ] 没有包含敏感信息（密码、API 密钥等）

## 开发环境设置

参考 [README.md](README.md) 中的"快速开始"部分设置开发环境。

## 测试

在提交 PR 之前，请确保：

1. 所有现有测试通过
2. 为新功能添加了测试（如果适用）
3. 手动测试了新功能

## 文档

- 如果你添加了新功能，请更新 `README.md`
- 如果修改了 API，请更新相关文档
- 代码注释应该清晰明了

## 行为准则

- 尊重他人，保持友好和专业
- 欢迎不同观点和经验
- 接受建设性批评
- 专注于对项目最有利的事情

## 许可证

通过贡献代码，你同意你的贡献将使用与项目相同的许可证。

---

感谢你的贡献！🎉

