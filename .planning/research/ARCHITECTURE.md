# 架构研究 — v1.2 功能集成分析

**领域:** 百度网盘 CLI 工具（bdpan-cli）
**研究日期:** 2026-06-08
**置信度:** HIGH

## 现有架构总览

```
┌───────────────────────────────────────────────────────────────────┐
│                         cmd/ 层（Cobra 命令入口）                    │
│  ┌──────────┐  ┌──────────┐  ┌──────────┐  ┌──────────┐          │
│  │ login.go │  │ list.go  │  │download.go│  │ root.go  │ ...      │
│  └────┬─────┘  └────┬─────┘  └────┬─────┘  └────┬─────┘          │
│       │              │              │              │                │
├───────┴──────────────┴──────────────┴──────────────┴────────────────┤
│                     internal/handler/ 业务编排层                      │
│  ┌──────────────────┐  ┌──────────────────┐  ┌──────────────────┐  │
│  │   AuthHandler    │  │   FileHandler    │  │   Request        │  │
│  │ (login/用户信息)  │  │ (文件CRUD/上传下载)│  │ (请求上下文)      │  │
│  └───────┬──────────┘  └───────┬──────────┘  └──────────────────┘  │
│          │                     │                                    │
├──────────┴─────────────────────┴────────────────────────────────────┤
│                   internal/ 支撑层                                   │
│  ┌────────────┐  ┌────────────┐  ┌────────────┐  ┌──────────────┐  │
│  │  config/   │  │  qrcode/   │  │  logger/   │  │   output/    │  │
│  │ 配置/凭证   │  │ 二维码渲染  │  │ 日志系统    │  │ 终端输出格式  │  │
│  │ access持久化│  │ bubbletea  │  │            │  │              │  │
│  └────────────┘  └────────────┘  └────────────┘  └──────────────┘  │
├────────────────────────────────────────────────────────────────────┤
│                   外部依赖                                           │
│  ┌──────────────────┐  ┌──────────────────┐  ┌──────────────────┐  │
│  │  go-bdpan SDK    │  │  charmbracelet/* │  │  gizak/termui    │  │
│  │  百度网盘 API     │  │  TUI 组件库       │  │  终端 UI 渲染    │  │
│  └──────────────────┘  └──────────────────┘  └──────────────────┘  │
└────────────────────────────────────────────────────────────────────┘
```

### 组件职责

| 组件 | 职责 | 实现方式 |
|------|------|----------|
| cmd/ | Cobra 命令定义、参数绑定、生命周期钩子 | 每个命令一个文件，init() 注册到 rootCmd |
| internal/handler/ | 业务编排、SDK 调用编排、错误处理 | AuthHandler/FileHandler 单例 + 接口抽象 |
| internal/config/ | 配置读写、access/credential 持久化 | viper + JSON 文件，sync.Once 保证单次初始化 |
| internal/qrcode/ | 二维码下载、ANSI 字符渲染、bubbletea TUI | 从 URL 下载图片 → 二值化 → ANSI 背景色块输出 |
| internal/dto/ | 请求/响应数据传输对象 | 简单结构体，无业务逻辑 |
| cmd/initial/ | 应用初始化（config + logger） | InitApp() 统一入口 |

## 功能 1：优化 login 命令二维码显示

### 当前实现分析

**数据流（当前）：**

```
用户执行 bdpan login
    ↓
cmd/login.go → handler.AuthHandler.CmdLogin()
    ↓
config.GetCredential() → 检查凭证是否存在
    ↓
handler.loginByCredential() → authSvc.GetDeviceCode() 获取二维码 URL
    ↓
handler.pollDeviceTokenWithQRCode() ──── goroutine 1: 后台轮询 token
    │                                    goroutine 2: qrcode.ShowQRCodeWithCallback()
    ↓
qrcode.downloadAndConvertQRCode() → http.Get(imageURL) → image.Decode()
    ↓
qrcode.imageToString() → ANSI 背景色块渲染（自适应终端高度）
    ↓
bubbletea qrModel → 展示二维码 + 倒计时 + 交互（q/Ctrl+C 取消）
```

**关键代码路径：**

1. `cmd/login.go:18` — 入口，调用 `handler.GetAuthHandler().CmdLogin(req)`
2. `internal/handler/auth.go:271` — `pollDeviceTokenWithQRCode()` 并发控制
3. `internal/qrcode/qrcode.go:241` — `ShowQRCodeWithCallback()` UI 展示入口
4. `internal/qrcode/qrcode.go:283` — `downloadAndConvertQRCode()` 图片下载与转换
5. `internal/qrcode/qrcode.go:310` — `imageToString()` 核心渲染逻辑

### 集成点分析

**可优化的环节：**

| 优化方向 | 涉及文件 | 当前状态 | 改动范围 |
|----------|----------|----------|----------|
| 二维码大小自适应 | `internal/qrcode/qrcode.go` | 已有 `detectQRMaxRows()` 和 `calcQRCodeScale()` | 修改 `imageToString()` 参数或新增配置项 |
| 支持参数调整大小 | `cmd/login.go` + `internal/dto/login.go` | 无命令行参数控制 | 新增 `--size` / `--scale` 参数 |
| 渲染质量提升 | `internal/qrcode/qrcode.go` | 固定阈值 140，4 模块静区 | 调整阈值/静区参数 |
| 移除 termui 依赖 | `internal/qrcode/qrcode.go:52` | `ShowByUrl()` 使用 termui（已弃用） | 删除 `ShowByUrl()` 和 `ShowByUrlWithSize()` |

**不需改动的组件：**

- `internal/handler/auth.go` — 登录流程逻辑不变
- `internal/config/` — 配置层不受影响
- `cmd/root.go` — 根命令无需改动

### 建议改动清单

**修改文件：**

1. **`cmd/login.go`** — 新增 `--size` / `--width` / `--height` 参数，传递给 handler
2. **`internal/dto/login.go`** — `LoginReq` 新增 `QRWidth` / `QRHeight` / `QRScale` 字段
3. **`internal/qrcode/qrcode.go`** — `imageToString()` 支持外部传入 scale 或目标宽度参数；可选删除废弃的 `ShowByUrl()` / `ShowByUrlWithSize()`

**新增文件：** 无

### 数据流变化

```
用户执行 bdpan login --width 60
    ↓
cmd/login.go → 解析 --width 参数 → dto.LoginReq{QRWidth: 60}
    ↓
handler.CmdLogin(req) → 传递 QRWidth 到 qrcode 层
    ↓
qrcode.imageToString(img, maxRows, targetWidth)  ← 新增 targetWidth 参数
    ↓
calcQRCodeScale(width, height, targetWidth, maxRows, quietZoneModules)
    ↓
渲染输出（宽度更窄，每行模块数更少，整体更紧凑）
```

## 功能 2：新增 logout 命令

### 当前登录状态管理分析

**存储位置：**

| 数据 | 文件路径 | 格式 | 内容 |
|------|----------|------|------|
| Access Token | `~/.local/share/bdpan/access.json` | JSON | accessToken, expiresIn, refreshToken, refreshTimestamp |
| Credential | `~/.local/share/bdpan/credential.json` | JSON | appId, appKey, secretKey |

**当前登出相关逻辑：**

- `config.GetAccess()` — 读取 access.json
- `config.SaveAccess()` — 写入 access.json
- `config.GetAccessToken()` — 获取 token 字符串
- `handler.AuthHandler` — 单例持有 `accessToken` 字段
- `cmd/root.go:72-85` — 根命令 Run 中检查登录状态（白名单 login/log/config）

### 集成点分析

**需要的交互：**

| 操作 | 涉及组件 | 说明 |
|------|----------|------|
| 删除 access.json | `config.DeleteAccess()` | 新增函数，删除 token 文件 |
| 重置 AuthHandler 单例 | `handler.ResetAuthHandler()` | 新增函数，清除内存中的 token |
| 白名单加入 logout | `cmd/root.go:72` | logout 命令无需登录即可执行 |
| 可选：清除 credential | `config.DeleteCredential()` | 新增函数，用户可选是否清除 |

### 建议改动清单

**新增文件：**

1. **`cmd/logout.go`** — logout 命令定义

**修改文件：**

1. **`internal/config/access.go`** — 新增 `DeleteAccess()` 函数
2. **`internal/config/credential.go`** — 新增 `DeleteCredential()` 函数（可选清除）
3. **`internal/handler/auth.go`** — 新增 `ResetAuthHandler()` 函数，重置单例
4. **`cmd/root.go:72`** — 白名单加入 `"logout"`

### 数据流

```
用户执行 bdpan logout
    ↓
cmd/logout.go → handler.AuthHandler.CmdLogout()
    ↓
├── 删除 access.json → config.DeleteAccess()
│   ├── 读取 access 路径
│   ├── os.Remove(path)
│   └── 返回 error（文件不存在视为成功）
│
├── 重置内存状态 → handler.ResetAuthHandler()
│   └── authHandler = nil（下次 GetAuthHandler() 重新初始化）
│
├── 可选：询问是否清除 credential
│   └── config.DeleteCredential()
│
└── 输出 "已登出" 提示
```

### logout 命令参数设计

```go
// cmd/logout.go
var logoutCmd = &cobra.Command{
    Use:   "logout",
    Short: "登出网盘",
    Long:  `清除本地保存的登录凭证，退出当前账户。`,
    Run: func(cmd *cobra.Command, args []string) {
        err := handler.GetAuthHandler().CmdLogout()
        handleCmdErr(err)
    },
}
```

## 构建顺序建议

### 阶段 1：logout 命令（优先）

**理由：** PROJECT.md 明确标注"优先实现 logout 命令"，且依赖关系简单。

```
Step 1: config 层
  └── internal/config/access.go — 新增 DeleteAccess()

Step 2: handler 层
  └── internal/handler/auth.go — 新增 CmdLogout() + ResetAuthHandler()

Step 3: cmd 层
  ├── cmd/logout.go — 新增命令
  └── cmd/root.go — 白名单加入 "logout"

Step 4: 测试
  ├── internal/config/access_test.go — 测试 DeleteAccess()
  └── internal/handler/auth_test.go — 测试 CmdLogout()
```

### 阶段 2：优化二维码显示

**理由：** 可独立于 logout 实现，不阻塞其他功能。

```
Step 1: dto 层
  └── internal/dto/login.go — LoginReq 新增 QRWidth/QRScale 字段

Step 2: qrcode 层
  └── internal/qrcode/qrcode.go — imageToString() 支持外部传参

Step 3: cmd 层
  └── cmd/login.go — 新增 --width 参数

Step 4: 清理（可选）
  └── internal/qrcode/qrcode.go — 删除废弃的 ShowByUrl()/ShowByUrlWithSize()

Step 5: 测试
  └── internal/qrcode/qrcode_test.go — 测试新参数
```

## 新增 vs 修改明确区分

### 新增组件

| 文件 | 类型 | 说明 |
|------|------|------|
| `cmd/logout.go` | 新增 | logout 命令定义 |
| `config.DeleteAccess()` | 新增函数 | 删除 access.json |
| `config.DeleteCredential()` | 新增函数 | 删除 credential.json（可选） |
| `handler.CmdLogout()` | 新增方法 | 登出业务编排 |
| `handler.ResetAuthHandler()` | 新增函数 | 重置单例 |

### 修改组件

| 文件 | 改动 | 影响范围 |
|------|------|----------|
| `cmd/root.go` | 白名单加入 "logout" | 仅白名单数组 |
| `internal/dto/login.go` | LoginReq 新增字段 | 向后兼容，新字段可选 |
| `internal/qrcode/qrcode.go` | imageToString() 参数扩展 | 需同步更新调用方 |
| `cmd/login.go` | 新增 --width 参数 | 向后兼容 |

### 不变组件

- `internal/handler/service.go` — 接口层无需改动
- `internal/config/config.go` — Config 结构体无需改动
- `internal/config/bdpan-cli.go` — 全局配置逻辑无需改动
- `cmd/initial/` — 初始化流程无需改动

## 关键设计决策

### D-logout-1: logout 是否清除 credential？

**选项：**
- A) 只清除 access.json，保留 credential.json（推荐）
- B) 同时清除两者

**推荐 A：** credential 是应用级配置（AppID/AppKey/SecretKey），与用户登录状态无关。清除后再次登录需重新输入，体验差。

### D-logout-2: logout 是否调用百度 API 取消授权？

**选项：**
- A) 仅清除本地文件（推荐）
- B) 调用百度 API 注销 token

**推荐 A：** 百度网盘 OAuth 没有标准的 token 撤销接口，且 token 有过期机制。清除本地文件即可达到"登出"效果。

### D-qr-1: 二维码大小参数命名

**选项：**
- A) `--width <int>` — 指定终端列宽（推荐）
- B) `--size <int>` — 指定模块数
- C) `--scale <int>` — 指定缩放倍数

**推荐 A：** 用户最直观的理解是"二维码占多少列宽"，内部由 `calcQRCodeScale()` 转换为实际 scale。

## 潜在风险

| 风险 | 影响 | 缓解措施 |
|------|------|----------|
| logout 时 access.json 不存在 | 报错影响用户体验 | `DeleteAccess()` 对文件不存在的情况返回 nil |
| AuthHandler 单例重置后并发访问 | 竞态条件 | 使用 sync.Once 保护，或在 logout 后不再调用 |
| 二维码宽度参数过小导致不可扫描 | 扫码失败 | 设置最小宽度限制（如 40 列） |
| 删除 ShowByUrl() 破坏外部调用 | 编译失败 | 检查是否有外部引用，确认后删除 |

## 依赖关系图

```
logout 命令依赖链:
  cmd/logout.go
    └── handler.CmdLogout()
          ├── config.DeleteAccess()     ← 新增
          └── handler.ResetAuthHandler() ← 新增

二维码优化依赖链:
  cmd/login.go (--width 参数)
    └── dto.LoginReq.QRWidth           ← 新增
          └── handler.CmdLogin(req)
                └── qrcode.imageToString(img, maxRows, targetWidth)  ← 修改
```

## 参考资料

- 项目源码: `cmd/login.go`, `internal/handler/auth.go`, `internal/qrcode/qrcode.go`
- 配置层: `internal/config/access.go`, `internal/config/credential.go`
- 项目决策: `CLAUDE.md` (项目概述与命令说明)
- 里程碑定义: `.planning/PROJECT.md` (v1.2 目标)

---
*架构研究完成: 2026-06-08*
*研究范围: v1.2 里程碑 — 优化 login 二维码显示 + 新增 logout 命令*
