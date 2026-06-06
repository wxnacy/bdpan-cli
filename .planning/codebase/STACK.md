# Technology Stack

**Analysis Date:** 2026/06/06

## Languages

**Primary:**
- Go 1.24.0 - 主要开发语言，用于整个 CLI 工具的实现

**Secondary:**
- YAML - 配置文件格式
- JSON - 数据存储格式（凭证、访问令牌等）
- SQL - SQLite 数据库操作（通过 GORM）

## Runtime

**Environment:**
- Go 1.24.0 - 主要运行时
- SQLite3 - 本地数据库存储

**Package Manager:**
- Go Modules - 依赖管理
- Lockfile: `go.sum`（已存在）

## Frameworks

**Core:**
- Cobra - CLI 框架，用于命令行参数解析和子命令管理
- Viper - 配置管理框架，支持 YAML 配置文件
- GORM - ORM 框架，用于数据库操作
- Bubble Tea - TUI 框架，用于交互式终端界面

**Testing:**
- 未检测到专门的测试框架（仅有 `config_test.go` 文件）

**Build/Dev:**
- GoReleaser - 构建和发布工具，支持跨平台编译和 Homebrew 发布
- Make - 构建脚本管理

## Key Dependencies

**Critical:**
- `github.com/wxnacy/bdpan v0.5.2` - 百度网盘核心 SDK，提供文件操作 API
- `github.com/wxnacy/go-bdpan v0.1.9` - 百度网盘 Go 客户端库
- `github.com/spf13/cobra v1.7.0` - CLI 框架，所有命令的入口
- `github.com/spf13/viper v1.19.0` - 配置管理
- `gorm.io/gorm v1.25.7` - 数据库 ORM
- `gorm.io/driver/sqlite v1.5.7` - SQLite 驱动

**Infrastructure:**
- `github.com/charmbracelet/bubbletea v1.2.0` - TUI 框架，用于交互式界面
- `github.com/charmbracelet/lipgloss v1.1.1` - TUI 样式库
- `github.com/charmbracelet/huh v0.6.0` - 表单组件库
- `github.com/sirupsen/logrus v1.9.3` - 日志框架
- `github.com/lestrrat-go/file-rotatelogs v2.4.0` - 日志轮转
- `github.com/boombuler/barcode v1.0.2` - 二维码生成
- `github.com/wxnacy/dler/godler v0.0.0-20230502090212` - 下载器框架
- `github.com/wxnacy/go-tasker v1.0.0` - 任务执行器

## Configuration

**Environment:**
- 配置文件路径：`~/.config/bdpan-cli/config.yml`
- 凭证文件路径：`~/.local/share/bdpan/credential.json`
- 访问令牌路径：`~/.local/share/bdpan/access.json`
- 数据目录：`~/.local/share/bdpan/`
- 日志目录：`~/.local/share/bdpan/log/`
- 数据库文件：`~/.local/share/bdpan/bdpan.db`

**Build:**
- GoReleaser 配置：`.goreleaser.yaml`
- Makefile：`Makefile`
- 环境变量：`.envrc`（已存在）

## Platform Requirements

**Development:**
- Go 1.24.0+
- SQLite3 开发库
- 支持 CGO（SQLite 驱动需要）

**Production:**
- 支持平台：Linux（amd64, arm64）、macOS（amd64, arm64）
- 无外部依赖，单二进制文件部署
- 本地 SQLite 数据库，无需外部数据库服务

---

*Stack analysis: 2026/06/06*
