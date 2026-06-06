# External Integrations

**Analysis Date:** 2026/06/06

## APIs & External Services

**百度网盘 API:**
- 服务: 百度网盘开放平台 API，用于文件管理操作
- SDK/Client: `github.com/wxnacy/bdpan` 和 `github.com/wxnacy/go-bdpan`
- Auth: OAuth 2.0 设备授权模式，通过 AppID、AppKey、SecretKey 认证
- 功能:
  - 文件列表查询 (`bdpan.GetFileList`)
  - 文件详情获取 (`bdpan.GetFileInfo`)
  - 文件删除 (`bdpan.DeleteFiles`)
  - 文件重命名 (`bdpan.RenameFiles`)
  - 文件移动 (`bdpan.MoveFiles`)
  - 用户信息获取 (`bdpan.GetUserInfo`)
  - 配额信息获取 (`bdpan.GetPanInfo`)
  - 设备授权 (`bdpan.GetDeviceCode`, `bdpan.GetDeviceToken`)

**下载链接服务:**
- 服务: 百度网盘文件下载服务
- 使用方式: 通过 `file.Dlink` 获取下载链接，需要在请求头中设置 `User-Agent: pan.baidu.com`
- 功能: 支持 HTTP Range 分片下载，用于大文件断点续传

**二维码登录服务:**
- 服务: 百度网盘设备授权二维码
- 使用方式: 从 `deviceCode.QrcodeURL` 获取二维码图片 URL
- 功能: 下载二维码图片并在终端显示，用于手机扫码登录

## Data Storage

**数据库:**
- 类型: SQLite3（本地嵌入式数据库）
- 连接: 通过 `config.GetDBFile()` 获取数据库文件路径
- 客户端: GORM ORM 框架
- 配置: WAL 模式，支持并发读写
- 存储内容:
  - 文件信息缓存 (`model.File`)
  - 上传历史记录 (`model.UploadHistory`)
  - 用户信息 (`model.User`)
  - 网盘配额信息 (`model.Pan`)
  - 任务管理 (`model.Task`, `model.TaskChild`)
  - 快捷方式 (`model.Quick`)

**文件存储:**
- 本地文件系统: 用户下载的文件存储在本地目录
- 缓存目录: `~/.local/share/bdpan/cache/`，用于下载分片缓存
- 配置文件: YAML 格式配置文件
- 凭证文件: JSON 格式存储 AppID、AppKey、SecretKey
- 访问令牌: JSON 格式存储 AccessToken、RefreshToken

**缓存:**
- 内存缓存: 全局单例模式存储配置、处理器实例
- 文件缓存: 下载分片缓存，支持断点续传
- 数据库缓存: 文件列表、文件详情等数据缓存到 SQLite

## Authentication & Identity

**认证方式:**
- OAuth 2.0 设备授权模式
- 实现流程:
  1. 用户输入 AppID、AppKey、SecretKey（首次使用）
  2. 调用 `bdpan.GetDeviceCode` 获取设备代码和二维码 URL
  3. 用户使用百度网盘 APP 扫描二维码授权
  4. 轮询 `bdpan.GetDeviceToken` 获取访问令牌
  5. 保存 AccessToken 和 RefreshToken 到本地文件
- 令牌过期: 通过 `access.IsExpired()` 检查，过期后需要重新登录
- 凭证存储: `~/.local/share/bdpan/credential.json`
- 令牌存储: `~/.local/share/bdpan/access.json`

## Monitoring & Observability

**错误追踪:**
- 日志框架: Logrus（结构化日志）
- 日志轮转: 使用 `file-rotatelogs` 按日期轮转，最多保留 10 个文件
- 日志位置: `~/.local/share/bdpan/log/bdpan.log.YYYYMMDD`
- 日志级别: 支持 Debug、Info、Error 等级别，可通过 `--verbose` 参数开启详细日志

**进度监控:**
- 下载进度: Bubble Tea TUI 进度条，支持实时更新
- 任务状态: SQLite 数据库存储任务状态，支持心跳检测和取消操作
- 速度计算: 基于心跳间隔计算下载速度

## CI/CD & Deployment

**构建工具:**
- GoReleaser: 自动化构建和发布
  - 配置文件: `.goreleaser.yaml`
  - 构建目标: Linux (amd64, arm64)、macOS (amd64, arm64)
  - 版本注入: 通过 `ldflags` 注入版本号
  - Homebrew 发布: 自动更新 homebrew-tap 仓库

**部署方式:**
- 单二进制文件: 编译后单个可执行文件，无外部依赖
- 安装方式:
  - `make install`: 安装到 GOPATH
  - Homebrew: 通过 `brew install wxnacy/tap/bdpan`
  - 手动下载: 从 GitHub Releases 下载

## Environment Configuration

**配置文件:**
- `config.yml`: 主配置文件，包含应用名称、OAuth 作用域、数据目录等
- `credential.json`: 百度网盘应用凭证
- `access.json`: 访问令牌和刷新令牌

**环境变量:**
- 未检测到环境变量配置（使用配置文件管理）

**数据目录结构:**
```
~/.local/share/bdpan/
├── bdpan.db              # SQLite 数据库
├── bdpan.db-wal          # WAL 日志
├── bdpan.db-shm          # 共享内存
├── credential.json       # 应用凭证
├── access.json           # 访问令牌
├── log/                  # 日志目录
│   └── bdpan.log.YYYYMMDD
└── cache/                # 下载缓存
    └── {md5}/            # 按文件 MD5 分目录
        └── chunk_0       # 分片文件
```

## Webhooks & Callbacks

**传入回调:**
- 无（CLI 工具，不接收外部回调）

**发出请求:**
- 百度网盘 API 请求
- 二维码图片下载请求
- 文件下载请求（支持 HTTP Range）

## Task Management

**任务存储:**
- 存储位置: SQLite 数据库 (`model.Task`, `model.TaskChild`)
- 任务类型: 下载任务（可扩展）
- 任务状态: 运行中、已完成、失败、已取消、陈旧
- 幂等性: 通过 `BuildIdentitySHA1` 生成唯一标识，避免重复任务
- 心跳机制: 每 5 秒更新任务进度，支持协作式取消
- 任务恢复: 支持断点续传，通过检查分片文件大小恢复下载进度

---

*Integration audit: 2026/06/06*
